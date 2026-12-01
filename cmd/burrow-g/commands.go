package main

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// version is this release; change it before tagging a new one.
const version = "0.0.3"

func versionString() string { return "burrow-G " + version }

const usage = `burrow-G — find and resume your AI coding agent sessions.

Usage:
  burrow-g                 open the terminal UI
  burrow-g list            print every session (refreshes all agents)
  burrow-g resume <id>     resume by id or title prefix, or --last
  burrow-g setup-sudo      let 'sudo burrow-g' work (once, asks for your password)
  burrow-g version         print the version
  burrow-g help            show this help

In the UI:
  ↑/↓      move              enter    open session (new tab, or here)
  →/tab    go to sessions    o        resume here
  ←/esc    back to agents    /        search
  b        bookmark (★)      r        refresh
  ctrl+k   commands          q        quit

Data: ~/.local/share/burrow-g (agents' own files are only read, never changed)
`

func printUsage(w io.Writer) { fmt.Fprint(w, usage) }

// refreshAll refreshes every agent into the database, then returns all rows.
func refreshAll(store *db.DB, sources []session.Source, warn io.Writer) []session.Session {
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

// pickSession finds exactly one session by id or title prefix (or the newest
// one for "--last"), plus its agent's source. With no match it refreshes the
// agents once and looks again; with several it prints them to out.
func pickSession(store *db.DB, sources []session.Source, query, home string, out io.Writer) (session.Session, session.Source, error) {
	find := store.Find
	if query == "--last" {
		find = func(string) ([]session.Session, error) { return store.Latest() }
	}
	matches, err := find(query)
	if err == nil && len(matches) == 0 {
		refreshAll(store, sources, out)
		matches, err = find(query)
	}
	if err != nil {
		return session.Session{}, nil, err
	}
	if len(matches) == 0 {
		return session.Session{}, nil, fmt.Errorf("no session id or title starts with %q", query)
	}
	if len(matches) > 1 {
		printList(out, matches, home, time.Now())
		return session.Session{}, nil, fmt.Errorf("%d sessions match %q, type more of the id or title", len(matches), query)
	}

	src, err := findSource(sources, matches[0].Agent)
	return matches[0], src, err
}

func findSource(sources []session.Source, agent string) (session.Source, error) {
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

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
