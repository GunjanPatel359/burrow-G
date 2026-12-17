package antigravity

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Builders for protobuf messages: a message is its fields joined.

func tag(num, wire int) []byte { return binary.AppendUvarint(nil, uint64(num)<<3|uint64(wire)) }

func vint(num int, v uint64) []byte { return append(tag(num, 0), binary.AppendUvarint(nil, v)...) }

func bytesField(num int, b []byte) []byte {
	out := append(tag(num, 2), binary.AppendUvarint(nil, uint64(len(b)))...)
	return append(out, b...)
}

func text(num int, s string) []byte { return bytesField(num, []byte(s)) }

func msgOf(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

var t0 = time.Date(2026, 7, 18, 8, 8, 27, 500, time.UTC)

// at is step metadata: its time, and the tool call it answers if any.
func at(sec int, callID string) []byte {
	ts := msgOf(vint(1, uint64(t0.Unix())+uint64(sec)), vint(2, 500))
	md := msgOf(bytesField(metaCreatedAt, ts))
	if callID != "" {
		md = msgOf(md, bytesField(metaToolCall, msgOf(text(1, callID), text(2, "tool"))))
	}
	return bytesField(stepMetadata, md)
}

// conversation writes conversations/<id>.db with the given steps, and the
// summaries row Export reads the title and folder from.
func conversation(t *testing.T, id string, steps ...[]byte) Source {
	t.Helper()
	dir := home(t, `INSERT INTO conversation_summaries VALUES ('`+id+`', '', 'Convert movies', '2026-07-18 16:47:31+00:00', '["file:///home/u/movies"]', '');`)
	db, err := sql.Open("sqlite", filepath.Join(dir, "conversations", id+".db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE steps (idx integer, step_type integer, step_payload blob, PRIMARY KEY (idx))`); err != nil {
		t.Fatal(err)
	}
	for i, s := range steps {
		if _, err := db.Exec(`INSERT INTO steps VALUES (?, 0, ?)`, i, s); err != nil {
			t.Fatal(err)
		}
	}
	return Source{Home: dir}
}

func export(t *testing.T, src Source, id string) (portable.Header, []portable.Record, portable.End) {
	t.Helper()
	var buf bytes.Buffer
	w := portable.NewWriter(&buf, "test")
	if err := src.Export(session.Session{ID: id}, w); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := portable.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	var records []portable.Record
	for {
		rec, err := r.Next()
		if err != nil {
			break
		}
		records = append(records, rec)
	}
	return r.Header(), records, r.End()
}

func TestExport(t *testing.T) {
	id := "5cada0d2"
	src := conversation(t, id,
		msgOf(at(0, ""), bytesField(stepUserInput, msgOf(text(2, "convert these movies"), bytesField(3, text(1, "convert these movies"))))),
		// The reply thinks, says something and calls two tools.
		msgOf(at(1, ""), bytesField(stepPlannerResponse, msgOf(
			text(3, "look first"), text(1, "Let me look."),
			bytesField(7, msgOf(text(1, "c1"), text(2, "list_dir"), text(3, `{"DirectoryPath":"/home/u/movies"}`))),
			bytesField(7, msgOf(text(1, "c2"), text(2, "run_command"), text(3, "not json"))),
		))),
		msgOf(at(2, "c1"), bytesField(stepListDirectory, msgOf(
			bytesField(3, msgOf(text(1, "new"), vint(2, 1))), bytesField(3, text(1, "a.mkv"))))),
		// A long result: agy cut it short and saved the whole output beside it.
		msgOf(at(3, "c2"), bytesField(stepGeneric, bytesField(2, text(1, "Command exited…")))),
		// Steps agy adds itself, and one checkpoint that only names the task.
		msgOf(at(4, ""), bytesField(114, text(1, "system note"))),
		msgOf(at(4, ""), bytesField(stepCheckpoint, msgOf(text(5, "Convert movies"), vint(9, 1)))),
		msgOf(at(5, ""), bytesField(stepPlannerResponse, msgOf(
			text(1, "Converting."),
			bytesField(7, msgOf(text(1, "c3"), text(2, "run_command"), text(3, `{"CommandLine":"ffmpeg"}`))),
		))),
		// A tool that failed, of a kind Export doesn't read.
		msgOf(at(6, "c3"), bytesField(stepError, text(2, "ffmpeg not found")), bytesField(999, text(1, "?"))),
		msgOf(at(7, ""), bytesField(stepCheckpoint, text(5, "The user converts movies for a TV."))),
		[]byte{0x0a, 0x7f}, // cut off
		// A result after a compaction has no reply open: it is its own record.
		msgOf(at(8, "c4"), bytesField(stepRunCommand, msgOf(vint(6, 1), bytesField(21, text(1, "boom"))))),
	)
	long := filepath.Join(src.Home, "brain", id, ".system_generated", "steps", "3", "output.txt")
	if err := os.MkdirAll(filepath.Dir(long), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(long, []byte("Command exited with code 0.\nall of it"), 0o644); err != nil {
		t.Fatal(err)
	}

	h, records, end := export(t, src, id)
	if h.Agent != "antigravity" || h.ID != id || h.Title != "Convert movies" || h.Dir != "/home/u/movies" {
		t.Errorf("header = %+v", h)
	}
	if !h.Created.Equal(t0) || !h.Updated.Equal(t0.Add(8*time.Second)) {
		t.Errorf("created %v updated %v", h.Created, h.Updated)
	}

	var got []string
	for _, r := range records {
		line := r.Kind + " " + r.Role + ":"
		if r.Kind == "compaction" {
			line += " " + r.Text
		}
		for _, p := range r.Parts {
			line += " " + p.Type + "(" + p.ID + p.Name + "|" + strings.ReplaceAll(p.Text, "\n", "/") + string(p.Input)
			if p.Error {
				line += "|error"
			}
			line += ")"
		}
		got = append(got, line)
	}
	want := []string{
		"message user: text(|convert these movies)",
		`message assistant: reasoning(|look first) text(|Let me look.) tool_call(c1list_dir|{"DirectoryPath":"/home/u/movies"}) tool_call(c2run_command|"not json")`,
		"message user: tool_result(c1|new//a.mkv) tool_result(c2|Command exited with code 0./all of it)",
		`message assistant: text(|Converting.) tool_call(c3run_command|{"CommandLine":"ffmpeg"})`,
		"message user: tool_result(c3|error: ffmpeg not found|error)",
		"compaction : The user converts movies for a TV.",
		"message user: tool_result(c4|exit 1/boom)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("records:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if end.Dropped["unreadable step"] != 1 || end.Dropped["bookkeeping step"] != 2 {
		t.Errorf("dropped = %v", end.Dropped)
	}
}

// Images are stored as Media: inline in a tool result, as a file under
// brain/<id>/ in a prompt. Anything else is counted, never read from elsewhere.
func TestExport_Images(t *testing.T) {
	id := "img"
	media := func(mime string, rest []byte) []byte { return msgOf(text(1, mime), rest) }
	src := conversation(t, id,
		msgOf(at(0, ""), bytesField(stepUserInput, msgOf(text(2, "what is this"),
			bytesField(9, media("image/png", text(5, "/elsewhere/antigravity-cli/brain/img/.user_uploaded/a.png")))))),
		// An image with no text is still a prompt.
		msgOf(at(1, ""), bytesField(stepUserInput, bytesField(9, media("image/png", text(5, "/x/brain/img/.user_uploaded/a.png"))))),
		msgOf(at(2, ""), bytesField(stepPlannerResponse, bytesField(7, msgOf(text(1, "c1"), text(2, "read_file"), text(3, "{}"))))),
		msgOf(at(3, "c1"), bytesField(stepGeneric, bytesField(2, msgOf(text(1, "binary file"), bytesField(4, media("image/gif", text(2, "GIF"))))))),
		// Not an image, outside the conversation's folder, and gone.
		msgOf(at(4, ""), bytesField(stepUserInput, msgOf(text(2, "and these"),
			bytesField(9, media("application/pdf", text(2, "%PDF"))),
			bytesField(9, media("image/png", text(5, "/x/brain/img/../../secret.png"))),
			bytesField(9, media("image/png", text(5, "/etc/hostname"))),
			bytesField(9, media("image/png", text(5, "/x/brain/img/gone.png")))))),
	)
	for path, data := range map[string]string{"brain/img/.user_uploaded/a.png": "PNG", "secret.png": "no"} {
		path = filepath.Join(src.Home, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, records, end := export(t, src, id)
	var got []string
	for _, r := range records {
		for _, p := range r.Parts {
			got = append(got, strings.Join([]string{r.Role, p.Type, p.ID, p.Text, p.MediaType, p.Data}, "|"))
		}
	}
	want := []string{
		"user|text||what is this||", "user|image|||image/png|UE5H",
		"user|image|||image/png|UE5H",
		"assistant|tool_call|c1|||",
		"user|tool_result|c1|binary file||", "user|image|c1||image/gif|R0lG",
		"user|text||and these||",
	}
	if !slices.Equal(got, want) {
		t.Errorf("parts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if end.Dropped["attached file"] != 4 {
		t.Errorf("dropped = %v, want 4 attached files", end.Dropped)
	}
}

func TestExport_BadID(t *testing.T) {
	src := conversation(t, "a")
	for _, id := range []string{"", "../a", "a/../a", "missing"} {
		var buf bytes.Buffer
		if err := src.Export(session.Session{ID: id}, portable.NewWriter(&buf, "test")); err == nil {
			t.Errorf("Export(%q) = nil, want an error", id)
		}
	}
}

func TestFields_Malformed(t *testing.T) {
	for _, b := range [][]byte{
		{0x0a, 0x05, 'a'},  // length past the end
		{0x80},             // varint cut off
		{0x0b},             // group wire type
		{0x09, 1, 2, 3, 4}, // fixed64 cut off
	} {
		if err := fields(b, func(int, uint64, []byte) {}); err == nil {
			t.Errorf("fields(%x) = nil, want an error", b)
		}
	}
}
