package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// version is this release; change it before tagging a new one.
const version = "0.0.5"

func versionString() string { return "burrow-G " + version }

const usage = `burrow-G — find and resume your AI coding agent sessions.

Usage:
  burrow-g                 open the terminal UI
  burrow-g list            print every session (refreshes all agents)
  burrow-g list --json     the same, one JSON object per line, for scripts
  burrow-g list --stats    per agent: count, oldest, newest, sessions idle over 30 days
  burrow-g resume <id>     resume a session by id or id prefix
  burrow-g export <id>     print a session in the portable format (-o file to save it)
  burrow-g setup-sudo      let 'sudo burrow-g' work (once, asks for your password)
  burrow-g version         print the version
  burrow-g help            show this help

In the UI:
  ↑/↓      move              enter    open session (new tab, or here)
  →/tab    go to sessions    o        resume here
  ←/esc    back to agents    /        search (title, folder, label)
  b        bookmark (✸)      l        labels
  e        save or continue  n        new label (agents pane)
  d        delete (trash)    u        restore (in Trash)
  r        refresh           x        delete for good (in Trash)
  ctrl+k   commands          q        quit

Data: ~/.local/share/burrow-g (agents' own files are only read; d moves one
into its trash, restorable for 30 days)
`

func printUsage(w io.Writer) { fmt.Fprint(w, usage) }

// refreshAll refreshes every agent into the database, then returns all rows.
func refreshAll(store *db.DB, sources []agents.Source, warn io.Writer) []session.Session {
	var all []session.Session
	for _, src := range sources {
		if err := store.Refresh(src); err != nil {
			fmt.Fprintf(warn, "warning: %s: %v\n", src.Name(), err)
		}
		list, err := store.List(src.Name())
		if err != nil {
			fmt.Fprintf(warn, "warning: %s: %v\n", src.Name(), err)
			continue
		}
		all = append(all, list...)
	}
	return all
}

// pickSession finds exactly one session by id prefix, plus its agent's source.
func pickSession(store *db.DB, sources []agents.Source, prefix string) (session.Session, agents.Source, error) {
	// An empty prefix would match every session.
	if strings.TrimSpace(prefix) == "" {
		return session.Session{}, nil, errors.New("usage: burrow-g resume <session-id-prefix> (the id prefix is empty)")
	}
	matches, err := store.Find(prefix)
	if err != nil {
		return session.Session{}, nil, err
	}
	if len(matches) == 0 {
		return session.Session{}, nil, fmt.Errorf("no session starts with %q (run 'burrow-g list' to refresh)", prefix)
	}
	if len(matches) > 1 {
		return session.Session{}, nil, fmt.Errorf("%d sessions match %q, type more of the id", len(matches), prefix)
	}

	src, err := findSource(sources, matches[0].Agent)
	return matches[0], src, err
}

func findSource(sources []agents.Source, agent string) (agents.Source, error) {
	for _, src := range sources {
		if src.Name() == agent {
			return src, nil
		}
	}
	return nil, fmt.Errorf("unknown agent %q", agent)
}

func printList(w io.Writer, list []session.Session, home string, now time.Time) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, s := range list {
		title := helpers.Truncate(s.Title, 50, "…")
		if s.Bookmarked {
			title = "★ " + title
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			title,
			s.Agent,
			helpers.ShortPath(s.Dir, home),
			helpers.TimeAgo(s.LastUsed, now),
			shortID(s.ID),
		)
	}
	tw.Flush()
}

// staleAfter is how long agents like Claude Code keep a session before
// deleting it themselves.
const staleAfter = 30 * 24 * time.Hour

// printStats writes one line per agent: session count, oldest and newest
// last-used time, and how many sessions are past staleAfter.
func printStats(w io.Writer, list []session.Session, now time.Time) {
	type stat struct {
		n, stale     int
		oldest, last time.Time
	}
	stats := map[string]*stat{}
	var names []string
	for _, s := range list {
		st := stats[s.Agent]
		if st == nil {
			st = &stat{oldest: s.LastUsed, last: s.LastUsed}
			stats[s.Agent] = st
			names = append(names, s.Agent)
		}
		st.n++
		if s.LastUsed.Before(st.oldest) {
			st.oldest = s.LastUsed
		}
		if s.LastUsed.After(st.last) {
			st.last = s.LastUsed
		}
		if now.Sub(s.LastUsed) > staleAfter {
			st.stale++
		}
	}
	sort.Strings(names)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, name := range names {
		st := stats[name]
		fmt.Fprintf(tw, "%s\t%d sessions\toldest %s\tnewest %s\t%d older than 30 days\n",
			name, st.n, helpers.TimeAgo(st.oldest, now), helpers.TimeAgo(st.last, now), st.stale)
	}
	tw.Flush()
}

// printJSON writes one JSON object per session, one per line, for scripts
// (jq, fzf): full id and folder, unlike printList.
func printJSON(w io.Writer, list []session.Session) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // keep <, > and & in titles as typed
	for _, s := range list {
		err := enc.Encode(struct {
			Agent      string    `json:"agent"`
			ID         string    `json:"id"`
			Title      string    `json:"title"`
			Dir        string    `json:"dir"`
			LastUsed   time.Time `json:"last_used"`
			Bookmarked bool      `json:"bookmarked"`
		}{s.Agent, s.ID, s.Title, s.Dir, s.LastUsed, s.Bookmarked})
		if err != nil {
			return err
		}
	}
	return nil
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
