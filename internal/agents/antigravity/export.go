package antigravity

// Export reads conversations/<id>.db itself: agy has no export command, and
// its ACP server's replay writes to the conversation and leaves out times and
// most tool outputs.
//
// Each row of steps holds one step as a serialized protobuf message,
// gemini_coder.Step, whose schema is embedded in the agy binary but not
// published. Only the fields below are read, by number; anything else is
// skipped, so a field agy adds later does no harm. Steps become records like
// every agent's export: one assistant record per reply, then one user record
// with that reply's tool results.

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
)

// Field numbers in gemini_coder.Step and the exa.cortex_pb messages it holds.
const (
	stepMetadata = 5  // CortexStepMetadata
	stepError    = 31 // CortexErrorDetails

	// The step's kind: one of these is set.
	stepCodeAction      = 10
	stepViewFile        = 14
	stepListDirectory   = 15
	stepGrepSearch      = 13
	stepUserInput       = 19
	stepPlannerResponse = 20
	stepRunCommand      = 28
	stepCheckpoint      = 30
	stepGeneric         = 140

	metaCreatedAt = 1 // Timestamp: 1 seconds, 2 nanos
	metaToolCall  = 4 // ChatToolCall: 1 id, 2 name, 3 arguments_json
)

// step is the part of one step Export uses.
type step struct {
	at      time.Time
	kind    int    // the field number of the step's kind, 0 if none is known
	body    []byte // that field's message
	callID  string // set on a tool step: the call it answers
	errText string
}

func parseStep(b []byte) (step, error) {
	var s step
	err := fields(b, func(num int, v uint64, data []byte) {
		switch num {
		case stepMetadata:
			fields(data, func(num int, _ uint64, data []byte) {
				switch num {
				case metaCreatedAt:
					s.at = timestamp(data)
				case metaToolCall:
					s.callID = str(data, 1)
				}
			})
		case stepError:
			s.errText = first(str(data, 1), str(data, 2)) // user_error_message, short_error
		case stepCodeAction, stepViewFile, stepListDirectory, stepGrepSearch, stepUserInput, stepPlannerResponse,
			stepRunCommand, stepCheckpoint, stepGeneric:
			s.kind, s.body = num, data
		}
	})
	return s, err
}

// eachStep calls each for every step of the conversation database at path,
// in order. A step that isn't a whole message is skipped.
func (a Source) eachStep(path string, each func(idx int, s step)) error {
	db, err := sql.Open("sqlite", agents.ReadOnlyDSN(path))
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT idx, step_payload FROM steps ORDER BY idx`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var idx int
		var payload []byte
		if err := rows.Scan(&idx, &payload); err != nil {
			return err
		}
		s, err := parseStep(payload)
		if err != nil {
			s = step{kind: -1}
		}
		each(idx, s)
	}
	return rows.Err()
}

// writeSteps writes the conversation's steps as records.
func (a Source) writeSteps(path, id string, w *portable.Writer) error {
	e := &emitter{w: w, upload: func(path string) ([]byte, error) { return a.upload(id, path) }}
	err := a.eachStep(path, func(idx int, s step) {
		if s.kind == -1 {
			w.Drop("unreadable step")
			return
		}
		long := ""
		if s.kind == stepGeneric {
			long = a.longOutput(id, idx)
		}
		e.step(s, long)
	})
	if err != nil {
		return err
	}
	e.flush()
	return e.err
}

// longOutput is the full output agy saved beside a long tool result, or "".
func (a Source) longOutput(id string, idx int) string {
	data, err := os.ReadFile(filepath.Join(a.Home, "brain", id, ".system_generated", "steps", fmt.Sprint(idx), "output.txt"))
	if err != nil {
		return ""
	}
	return string(data)
}

// upload reads a file agy saved for the conversation, named by its full path.
// Only files under brain/<id>/ are read, whatever path the step holds.
func (a Source) upload(id, path string) ([]byte, error) {
	_, rel, ok := strings.Cut(path, "/brain/"+id+"/")
	if !ok {
		return nil, os.ErrNotExist
	}
	f, err := os.OpenInRoot(filepath.Join(a.Home, "brain", id), rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

type emitter struct {
	w       *portable.Writer
	upload  func(path string) ([]byte, error)
	reply   *portable.Record // assistant reply in progress
	results []portable.Part  // its tool results so far
	err     error
}

func (e *emitter) write(r portable.Record) {
	if e.err == nil {
		e.err = e.w.Record(r)
	}
}

func (e *emitter) flush() {
	if e.reply != nil {
		e.write(*e.reply)
	}
	if len(e.results) > 0 {
		at := time.Time{}
		if e.reply != nil {
			at = e.reply.Time
		}
		e.write(portable.Record{Kind: "message", Role: "user", Time: at, Parts: e.results})
	}
	e.reply, e.results = nil, nil
}

func (e *emitter) step(s step, long string) {
	switch {
	case s.kind == stepUserInput:
		// user_response is the prompt; items repeat it as text pieces.
		text := str(s.body, 2)
		if text == "" {
			text = strings.Join(strs(s.body, 3, 1), "")
		}
		var parts []portable.Part
		if strings.TrimSpace(text) != "" {
			parts = append(parts, portable.Part{Type: "text", Text: text})
		}
		parts = append(parts, e.images(s.body, 9, "")...)
		if len(parts) == 0 {
			e.w.Drop("empty prompt")
			return
		}
		e.flush()
		e.write(portable.Record{Kind: "message", Role: "user", Time: s.at, Parts: parts})
	case s.kind == stepPlannerResponse:
		e.planner(s)
	case s.kind == stepCheckpoint:
		// An intent_only checkpoint only names the task; session_summary is
		// a real summary of what came before.
		if summary := str(s.body, 5); summary != "" && !boolean(s.body, 9) {
			e.flush()
			e.write(portable.Record{Kind: "compaction", Time: s.at, Text: summary})
			return
		}
		e.w.Drop("bookkeeping step")
	case s.callID != "":
		text, ok := output(s, long)
		if !ok {
			e.w.Drop("tool output not read")
		}
		if s.errText != "" {
			text = strings.TrimSpace(text + "\nerror: " + s.errText)
		}
		res := []portable.Part{{Type: "tool_result", ID: s.callID, Text: text, Error: s.errText != ""}}
		if s.kind == stepGeneric {
			fields(s.body, func(num int, _ uint64, r []byte) {
				if num == 2 { // GenericStepResult
					res = append(res, e.images(r, 4, s.callID)...)
				}
			})
		}
		if e.reply == nil {
			e.write(portable.Record{Kind: "message", Role: "user", Time: s.at, Parts: res})
			return
		}
		e.results = append(e.results, res...)
	default: // system messages, history and config steps agy adds itself
		e.w.Drop("bookkeeping step")
	}
}

// images reads the Media messages in field num of b: 1 mime_type, then the
// data itself (2) or the path of the file agy saved (5). What isn't an image,
// or can't be read, is counted.
func (e *emitter) images(b []byte, num int, id string) []portable.Part {
	var parts []portable.Part
	fields(b, func(n int, _ uint64, m []byte) {
		if n != num {
			return
		}
		mime, data := str(m, 1), []byte(str(m, 2))
		if strings.HasPrefix(mime, "image/") && len(data) == 0 {
			data, _ = e.upload(str(m, 5))
		}
		if !strings.HasPrefix(mime, "image/") || len(data) == 0 {
			e.w.Drop("attached file")
			return
		}
		parts = append(parts, portable.Part{Type: "image", ID: id, MediaType: mime, Data: base64.StdEncoding.EncodeToString(data)})
	})
	return parts
}

// planner adds one planner response: its thinking, text and tool calls.
func (e *emitter) planner(s step) {
	thinking := str(s.body, 3)
	text := first(str(s.body, 8), str(s.body, 1)) // modified_response, response
	var calls []portable.Part
	fields(s.body, func(num int, _ uint64, data []byte) {
		if num == 7 { // tool_calls
			calls = append(calls, portable.Part{Type: "tool_call", ID: str(data, 1), Name: str(data, 2), Input: jsonOrString(str(data, 3))})
		}
	})
	if thinking == "" && text == "" && len(calls) == 0 {
		e.w.Drop("empty reply")
		return
	}
	// A reply after tool results answers them: it starts a new record.
	if e.reply != nil && len(e.results) > 0 {
		e.flush()
	}
	if e.reply == nil {
		e.reply = &portable.Record{Kind: "message", Role: "assistant", Time: s.at}
	}
	if thinking != "" {
		e.reply.Parts = append(e.reply.Parts, portable.Part{Type: "reasoning", Text: thinking})
	}
	if text != "" {
		e.reply.Parts = append(e.reply.Parts, portable.Part{Type: "text", Text: text})
	}
	e.reply.Parts = append(e.reply.Parts, calls...)
}

// output is a tool step's result as text; ok is false for a kind it can't read.
func output(s step, long string) (text string, ok bool) {
	switch s.kind {
	case stepGeneric:
		// GenericStepResult: 1 result, cut short when long is saved.
		if long != "" {
			return long, true
		}
		return msgField(s.body, 2, func(r []byte) string { return str(r, 1) }), true
	case stepRunCommand:
		out := msgField(s.body, 21, func(o []byte) string { return str(o, 1) }) // combined_output.full
		return fmt.Sprintf("exit %d\n%s", int32(varint(s.body, 6)), out), true
	case stepViewFile:
		return str(s.body, 4), true
	case stepCodeAction:
		return str(s.body, 26), true // description; the new text is in the call's input
	case stepListDirectory:
		var names []string
		fields(s.body, func(num int, _ uint64, r []byte) {
			if num == 3 { // results: 1 name, 2 is_dir
				name := str(r, 1)
				if boolean(r, 2) {
					name += "/"
				}
				names = append(names, name)
			}
		})
		return strings.Join(names, "\n"), true
	case stepGrepSearch:
		return str(s.body, 3), true // raw_output
	}
	return "", s.errText != ""
}

// jsonOrString keeps tool arguments that are JSON as they are and wraps
// anything else as a JSON string, so Input is always valid JSON.
func jsonOrString(s string) json.RawMessage {
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	b, _ := json.Marshal(s)
	return b
}

// header is the portable header for one conversation, titled like List.
func (a Source) header(id string) (portable.Header, error) {
	db, err := sql.Open("sqlite", agents.ReadOnlyDSN(filepath.Join(a.Home, "conversation_summaries.db")))
	if err != nil {
		return portable.Header{}, err
	}
	defer db.Close()
	var title, preview, uris string
	err = db.QueryRow(`SELECT COALESCE(title, ''), COALESCE(preview, ''), COALESCE(workspace_uris, '') FROM conversation_summaries WHERE conversation_id = ?`, id).Scan(&title, &preview, &uris)
	if errors.Is(err, sql.ErrNoRows) {
		return portable.Header{}, fmt.Errorf("antigravity conversation %q not found", id)
	}
	if err != nil {
		return portable.Header{}, err
	}
	return portable.Header{Agent: "antigravity", ID: id, Title: titleOf(a.renamed(id), title, preview), Dir: folder(uris)}, nil
}

// conversationFile is the conversation's own database. An id from the index
// names it, so one that could leave the folder is refused.
func (a Source) conversationFile(id string) (string, error) {
	if id == "" || id != url.PathEscape(id) || strings.Contains(id, "..") {
		return "", fmt.Errorf("antigravity conversation %q: bad id", id)
	}
	path := filepath.Join(a.Home, "conversations", id+".db")
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("antigravity conversation %q: %w", id, err)
	}
	return path, nil
}

// The protobuf wire format, only as much as Export needs: a message is a
// list of fields, each a number and a wire type (0 varint, 1 fixed 64 bit,
// 2 length delimited: strings, bytes and messages, 5 fixed 32 bit).

var errWire = errors.New("antigravity: malformed step")

// fields calls each for every field of the message b, in order: v is set for
// varints, data for length delimited fields.
func fields(b []byte, each func(num int, v uint64, data []byte)) error {
	for len(b) > 0 {
		key, n := uvarint(b)
		if n == 0 {
			return errWire
		}
		b = b[n:]
		num, wire := int(key>>3), key&7
		switch wire {
		case 0:
			v, n := uvarint(b)
			if n == 0 {
				return errWire
			}
			b = b[n:]
			each(num, v, nil)
		case 1, 5:
			size := 8
			if wire == 5 {
				size = 4
			}
			if len(b) < size {
				return errWire
			}
			b = b[size:]
		case 2:
			l, n := uvarint(b)
			if n == 0 || l > uint64(len(b)-n) {
				return errWire
			}
			each(num, 0, b[n:n+int(l)])
			b = b[n+int(l):]
		default:
			return errWire
		}
	}
	return nil
}

// uvarint reads a varint; n is 0 when b doesn't start with a whole one.
func uvarint(b []byte) (v uint64, n int) {
	for i := 0; i < len(b) && i < 10; i++ {
		v |= uint64(b[i]&0x7f) << (7 * i)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

// str is the last string field num of b, as protobuf keeps the last one.
func str(b []byte, num int) string {
	var s string
	fields(b, func(n int, _ uint64, data []byte) {
		if n == num {
			s = string(data)
		}
	})
	return s
}

// strs is field sub of every message field num of b.
func strs(b []byte, num, sub int) []string {
	var list []string
	fields(b, func(n int, _ uint64, data []byte) {
		if n == num {
			list = append(list, str(data, sub))
		}
	})
	return list
}

func varint(b []byte, num int) uint64 {
	var v uint64
	fields(b, func(n int, x uint64, _ []byte) {
		if n == num {
			v = x
		}
	})
	return v
}

func boolean(b []byte, num int) bool { return varint(b, num) != 0 }

// msgField reads the message field num of b with read.
func msgField(b []byte, num int, read func([]byte) string) string {
	var s string
	fields(b, func(n int, _ uint64, data []byte) {
		if n == num {
			s = read(data)
		}
	})
	return s
}

// timestamp reads a google.protobuf.Timestamp.
func timestamp(b []byte) time.Time {
	sec, nsec := varint(b, 1), varint(b, 2)
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(int64(sec), int64(nsec)).UTC()
}

func first(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}
