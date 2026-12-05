// Package session is the common shape for all agents' sessions, and how one
// is resumed. What an agent reader implements is agents.Source.
package session

import (
	"slices"
	"time"
)

type Session struct {
	Agent      string
	ID         string
	Title      string
	Dir        string
	LastUsed   time.Time
	Bookmarked bool
}

// Key is unique across agents, e.g. "claude:abc".
func (s Session) Key() string {
	return s.Agent + ":" + s.ID
}

// Sort puts bookmarked first, then newest first.
func Sort(list []Session, bookmarked func(Session) bool) {
	slices.SortStableFunc(list, func(a, b Session) int {
		aMarked, bMarked := bookmarked(a), bookmarked(b)
		if aMarked != bMarked {
			if aMarked {
				return -1
			}
			return 1
		}
		return b.LastUsed.Compare(a.LastUsed)
	})
}
