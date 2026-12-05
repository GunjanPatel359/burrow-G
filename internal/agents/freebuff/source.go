// Package freebuff reads Freebuff and Codebuff chats. Both CLIs run the same
// code and keep their chats in the same folder, in the same format.
package freebuff

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads chats from Home, usually ~/.config/manicode.
type Source struct {
	Home string
}

func (Source) Name() string { return "freebuff" }

func (f Source) List() ([]session.Session, error) {
	projects := filepath.Join(f.Home, "projects")
	entries, err := os.ReadDir(projects)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, agents.ErrMissing
	}
	if err != nil {
		return nil, err
	}

	// Chat ids are start times, unique only inside one project folder;
	// db.Save keeps the newest of a repeated id.
	var list []session.Session
	for _, project := range entries {
		if !project.IsDir() {
			continue
		}
		chatsDir := filepath.Join(projects, project.Name(), "chats")
		chats, err := os.ReadDir(chatsDir)
		if err != nil {
			continue
		}
		for _, c := range chats {
			if !c.IsDir() {
				continue
			}
			s, ok := readChat(filepath.Join(chatsDir, c.Name()), project.Name())
			if !ok {
				continue
			}
			list = append(list, s)
		}
	}
	return list, nil
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"freebuff", "--continue", s.ID}
}

// StartCommand always starts Codebuff: Freebuff takes no prompt, only the
// login and doctor commands. Without codebuff the Continue in dialog hides
// the row.
func (Source) StartCommand(prompt string) []string {
	return []string{"codebuff", prompt}
}

// sessionFiles is the whole chat folder. log.jsonl inside it is moved, never opened.
func (f Source) sessionFiles(s session.Session) (string, []string, error) {
	dir, _, err := f.chat(s)
	if err != nil {
		return "", nil, err
	}
	rel, err := filepath.Rel(f.Home, dir)
	if err != nil {
		return "", nil, err
	}
	return f.Home, []string{rel}, nil
}

// Trash moves the session's files into dir, in the same layout.
func (f Source) Trash(s session.Session, dir string) error {
	root, paths, err := f.sessionFiles(s)
	if err != nil {
		return err
	}
	return agents.Move(root, dir, paths)
}

// Restore finds the session in dir the way it does at home, and moves it back.
func (f Source) Restore(s session.Session, dir string) error {
	_, paths, err := Source{Home: dir}.sessionFiles(s)
	if err != nil {
		return err
	}
	return agents.Move(dir, f.Home, paths)
}

// Export reads the chat's files itself: Freebuff's /export asks the model
// for a Markdown summary, not data. The reader is in export.go.
func (f Source) Export(s session.Session, w *portable.Writer) error {
	dir, found, err := f.chat(s)
	if err != nil {
		return err
	}
	return writeMessages(dir, found, w)
}

// chat finds s's chat folder. List only shows a chat whose folder is named
// like its project folder, so that names where it is. The id is part of a
// path: refuse one that could leave chats/.
func (f Source) chat(s session.Session) (string, session.Session, error) {
	project := filepath.Base(s.Dir)
	if s.ID == "" || s.ID == "." || s.ID == ".." || strings.ContainsAny(s.ID, `/\`) || s.Dir == "" {
		return "", session.Session{}, fmt.Errorf("invalid freebuff chat id %q", s.ID)
	}
	dir := filepath.Join(f.Home, "projects", project, "chats", s.ID)
	found, ok := readChat(dir, project)
	if !ok {
		return "", session.Session{}, fmt.Errorf("freebuff chat %q not found", s.ID)
	}
	return dir, found, nil
}
