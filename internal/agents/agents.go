// Package agents is what every agent reader implements. Each agent lives in
// its own folder (claude/, codex/, …); cmd/burrow-g/main.go lists them.
package agents

import (
	"errors"

	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// ErrMissing is returned by List when the agent's files aren't there: it isn't
// installed, or its folder can't be reached right now.
var ErrMissing = errors.New("agent files not found")

// ErrUnsupported means this agent can't do that yet. Callers check it with
// errors.Is and say so, like ErrMissing.
var ErrUnsupported = errors.New("not supported for this agent")

// Source is implemented by each agent reader.
type Source interface {
	Name() string
	List() ([]session.Session, error)
	ResumeCommand(s session.Session) []string
	// StartCommand starts a new session with prompt as its first message.
	StartCommand(prompt string) []string
	// SessionFiles says where s is stored: its own files and folders,
	// relative to root (the agent's home). It moves nothing; the trash does
	// (spec 0006). Files other sessions share are left out. ErrUnsupported
	// when the agent keeps sessions in its database.
	SessionFiles(s session.Session) (root string, paths []string, err error)
	// Export streams s in the portable format, oldest record first. It uses
	// the agent's own export when that gives structured data, else reads
	// the agent's files itself (spec 0003).
	Export(s session.Session, w *portable.Writer) error
}
