// Package codex reads OpenAI Codex CLI sessions.
package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads sessions from Home, usually ~/.codex.
type Source struct {
	Home string
}

func (Source) Name() string { return "codex" }

func (c Source) List() ([]session.Session, error) {
	dir := filepath.Join(c.Home, "sessions")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, agents.ErrMissing
	}

	names := threadNames(filepath.Join(c.Home, "session_index.jsonl"))

	var list []session.Session
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// One unreadable entry below sessions/ must not fail the whole
			// list. An unreadable sessions/ itself must: an empty list would
			// replace the saved one.
			if path == dir {
				return err
			}
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || !strings.HasPrefix(d.Name(), "rollout-") || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		r, err := parseFile(path)
		if err != nil || r.ID == "" || r.Cwd == "" || r.Subagent {
			return nil
		}

		title := names[r.ID]
		if title == "" {
			title = helpers.Truncate(r.Prompt, 60, "…")
		}
		if title == "" {
			title = "(untitled)"
		}
		list = append(list, session.Session{
			Agent:    "codex",
			ID:       r.ID,
			Title:    title,
			Dir:      r.Cwd,
			LastUsed: info.ModTime(),
		})
		return nil
	})
	return list, err
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"codex", "resume", s.ID}
}

func (Source) StartCommand(prompt string) []string {
	return []string{"codex", prompt}
}

// Trash moves every rollout of the session into dir, in the same layout. A
// copy left behind would list the session again. session_index.jsonl holds
// every thread's name and stays, so the name is back on restore.
func (c Source) Trash(s session.Session, dir string) error {
	files, err := c.rolloutFiles(s.ID)
	if err != nil {
		return err
	}
	rels := make([]string, 0, len(files))
	for _, path := range files {
		rel, err := filepath.Rel(c.Home, path)
		if err != nil {
			return err
		}
		rels = append(rels, rel)
	}
	return agents.Move(c.Home, dir, rels)
}

// Restore finds the session in dir the way it does at home, and moves every
// copy back.
func (c Source) Restore(s session.Session, dir string) error {
	files, err := Source{Home: dir}.rolloutFiles(s.ID)
	if err != nil {
		return err
	}
	rels := make([]string, 0, len(files))
	for _, path := range files {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rels = append(rels, rel)
	}
	return agents.Move(dir, c.Home, rels)
}

type rollout struct {
	ID, Cwd, Prompt string
	Subagent        bool
}

type line struct {
	Type    string `json:"type"`
	Payload struct {
		ID      string          `json:"id"`
		Cwd     string          `json:"cwd"`
		Source  json.RawMessage `json:"source"`
		Type    string          `json:"type"`
		Message string          `json:"message"`
	} `json:"payload"`
}

var (
	metaMark   = []byte(`"session_meta"`)
	promptMark = []byte(`"user_message"`)
)

// parseFile reads the session meta and the first user prompt, then stops.
func parseFile(path string) (rollout, error) {
	var r rollout
	f, err := os.Open(path)
	if err != nil {
		return r, err
	}
	defer f.Close()

	br := bufio.NewReader(f)
	for r.ID == "" || r.Prompt == "" {
		raw, readErr := br.ReadBytes('\n')

		var l line
		switch {
		case r.ID == "" && bytes.Contains(raw, metaMark):
			if json.Unmarshal(raw, &l) == nil && l.Type == "session_meta" {
				r.ID = l.Payload.ID
				r.Cwd = l.Payload.Cwd
				r.Subagent = bytes.Contains(l.Payload.Source, []byte(`"subagent"`))
			}
		case r.Prompt == "" && bytes.Contains(raw, promptMark):
			if json.Unmarshal(raw, &l) == nil && l.Payload.Type == "user_message" {
				r.Prompt = l.Payload.Message
			}
		}

		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return r, readErr
		}
	}
	return r, nil
}

// threadNames maps session id to its name; later lines win.
func threadNames(path string) map[string]string {
	names := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return names
	}
	for raw := range bytes.SplitSeq(data, []byte("\n")) {
		var v struct {
			ID         string `json:"id"`
			ThreadName string `json:"thread_name"`
		}
		if json.Unmarshal(raw, &v) == nil && v.ID != "" && v.ThreadName != "" {
			names[v.ID] = v.ThreadName
		}
	}
	return names
}

// Export reads the session's rollout file itself: Codex has no export
// command. The reader is in export.go.
func (c Source) Export(s session.Session, w *portable.Writer) error {
	path, err := c.rolloutFile(s.ID)
	if err != nil {
		return err
	}
	h, err := c.header(path, s.ID)
	if err != nil {
		return err
	}
	if err := w.Header(h); err != nil {
		return err
	}
	return writeRollout(path, w)
}
