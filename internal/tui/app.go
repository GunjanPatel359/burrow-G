// Package tui is the terminal screen. app.go wires the components together.
package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/commands"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/launch"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/commandbar"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/details"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/picker"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/sessionlist"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/statusbar"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

type pane int

const (
	agentPane pane = iota
	sessionPane
)

type model struct {
	store   *db.DB
	sources []session.Source
	theme   theme.Theme
	env     theme.Env // what the terminal can draw; every theme.Get uses it

	agents   agentlist.Model
	sessions sessionlist.Model
	details  details.Model
	status   statusbar.Model
	bar      commandbar.Model
	picker   picker.Model

	focus    pane
	agent    session.Source
	launch   *Launch
	terminal launch.Terminal      // nil when new tabs aren't supported
	paint    func(lipgloss.Color) // sets the terminal background; nil in tests

	width, height int

	home     string // for showing paths with ~
	saves    string // folder Save to file writes to: ~/burrow-g/exports
	exports  string // folder a handoff's full export goes to
	handoffs string // folder handoff files go to
	version  string // burrow-G version, stamped into exports

	lookPath  func(string) (string, error) // exec.LookPath; tests fake it
	noResume  map[string]string            // agent -> resume program missing from PATH
	installed []string                     // agents whose CLI is on PATH
	moving    session.Session              // the session the picker is for

	saved   string   // theme to go back to when a preview ends
	help    []string // help text lines; nil when hidden
	helpTop int
}

// newModel builds the app. dark reports the terminal's background and picks
// the first theme when none is saved.
func newModel(store *db.DB, sources []session.Source, home string, term launch.Terminal, env theme.Env, dark func() bool) model {
	current := func() string {
		name, _ := store.Setting("theme")
		return theme.Initial(name, dark)
	}
	t := theme.Get(current(), env)
	svc := commands.New(command.Env{
		Store:   store,
		Themes:  theme.Names(),
		Current: current,
		Sources: sources,
		Home:    home,
		Keys:    keyLines(term != nil, t.Glyph),
	})
	m := model{
		store:    store,
		sources:  sources,
		home:     home,
		saves:    filepath.Join(home, "burrow-g", "exports"),
		exports:  filepath.Join(helpers.DataDir(home), "exports"),
		handoffs: filepath.Join(helpers.DataDir(home), "handoffs"),
		lookPath: exec.LookPath,
		theme:    t,
		env:      env,
		saved:    t.Name,
		agents:   agentlist.New(t),
		sessions: sessionlist.New(t, home),
		details:  details.New(t),
		status:   statusbar.New(t),
		bar:      commandbar.New(t, svc),
		picker:   picker.New(t),
		terminal: term,
		width:    100,
		height:   30,
	}
	m.loadAgents()
	if len(sources) > 0 {
		m.agent = sources[0]
		m.loadSessions()
		m.status.Busy("refreshing" + m.theme.Glyph.Ellipsis) // Init starts its spinner
	}
	m.setFocus(agentPane)
	m.resize()
	return m
}

// Launch is what to start in this terminal once the TUI exits: a session to
// resume, or an agent to continue one in.
type Launch struct {
	Dir   string   // the session's folder
	Argv  []string // ResumeCommand or StartCommand
	Title string
}

// Run shows the TUI and returns what to start in this terminal, or nil.
// version is stamped into exports.
func Run(store *db.DB, sources []session.Source, home string, term launch.Terminal, version string) (*Launch, error) {
	env := theme.DetectEnv(lipgloss.DefaultRenderer().Output().EnvColorProfile(), os.Getenv)
	lipgloss.SetColorProfile(env.Depth.Profile())
	bg := newBackground()
	defer bg.restore() // before main resumes a session in this terminal
	m := newModel(store, sources, home, term, env, bg.dark)
	m.version = version
	m.paint = bg.set
	m.paint(m.theme.Background)
	defer noWrap(os.Stdout)() // back on before main resumes a session

	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return nil, err
	}
	return final.(model).launch, nil
}

func (m model) Init() tea.Cmd {
	find := findAgents(m.sources, m.lookPath)
	if m.agent == nil {
		return find
	}
	return tea.Batch(refresh(m.store, m.agent), m.status.Tick(), find)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if k, ok := msg.(tea.KeyMsg); ok && m.picker.Opened() {
		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(k)
		return m, cmd
	}
	if k, ok := msg.(tea.KeyMsg); ok && m.bar.Opened() {
		var cmd tea.Cmd
		m.bar, cmd = m.bar.Update(k)
		return m, cmd
	}

	switch msg := msg.(type) {
	case spinner.TickMsg, statusbar.FadedMsg:
		var cmd tea.Cmd
		m.status, cmd = m.status.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil

	case refreshedMsg:
		m.loadAgents()
		if m.agent != nil && msg.agent == m.agent.Name() {
			m.loadSessions()
			if msg.err != nil {
				m.status.Error(msg.err)
			} else {
				return m, m.status.OK("refreshed")
			}
		}
		return m, nil

	case openedMsg:
		if msg.err != nil {
			m.status.Error(msg.err)
			return m, nil
		}
		return m, m.status.OK(fmt.Sprintf("opened %q in a new tab", msg.title))

	case agentsFoundMsg:
		m.installed = msg.names
		m.noResume = msg.noResume
		m.loadAgents()
		if m.agent != nil {
			m.syncDetails()
		}
		return m, nil

	case picker.ClosedMsg:
		return m, nil

	case picker.ChoseMsg:
		return m, m.move(msg)

	case handedOffMsg:
		switch {
		case errors.Is(msg.err, session.ErrUnsupported):
			m.status.Error(fmt.Errorf("export isn't supported for %s yet", agentlist.DisplayName(msg.s.Agent)))
		case msg.err != nil:
			m.status.Error(msg.err)
		case msg.here || m.terminal == nil:
			m.status.Clear()
			m.launch = &Launch{Dir: msg.s.Dir, Argv: msg.argv, Title: msg.s.Title}
			return m, tea.Quit
		default:
			return m, continueInTab(m.terminal, msg.s, msg.target, msg.argv)
		}
		return m, nil

	case continuedMsg:
		if msg.err != nil {
			m.status.Error(msg.err)
			return m, nil
		}
		return m, m.status.OK(fmt.Sprintf("continued %q in %s", msg.title, agentlist.DisplayName(msg.target)))

	case exportedMsg:
		switch {
		case errors.Is(msg.err, session.ErrUnsupported):
			m.status.Error(fmt.Errorf("export isn't supported for %s yet", agentlist.DisplayName(msg.agent)))
		case msg.err != nil:
			m.status.Error(msg.err)
		default:
			return m, m.status.OK("saved to " + helpers.ShortPath(msg.path, m.home))
		}
		return m, nil

	case bookmarkedMsg:
		if msg.err != nil {
			m.status.Error(msg.err)
			return m, nil
		}
		if m.agent != nil && msg.s.Agent == m.agent.Name() {
			m.loadSessions()
			m.sessions.Select(msg.s.Key()) // it moved; keep the cursor on it
			m.syncDetails()
		}
		if msg.on {
			return m, m.status.OK(fmt.Sprintf("bookmarked %q", msg.s.Title))
		}
		return m, m.status.OK(fmt.Sprintf("removed bookmark from %q", msg.s.Title))

	case agentlist.SelectedMsg:
		return m, m.selectAgent(msg.Name)

	case commandbar.RanMsg:
		m.setTheme(theme.Get(m.saved, m.env)) // drop any preview; a theme run sets it again
		return m, m.apply(msg.Event)

	case commandbar.PreviewMsg:
		if msg.Event == nil {
			m.setTheme(theme.Get(m.saved, m.env))
			return m, nil
		}
		return m, m.apply(msg.Event)

	case commandbar.ClosedMsg:
		m.setTheme(theme.Get(m.saved, m.env))
		return m, nil

	case tea.KeyMsg:
		if key.Matches(msg, keys.Command) {
			m.saved = m.theme.Name
			m.bar.Open()
			return m, nil
		}
		if m.help != nil {
			m.helpKey(msg)
			return m, nil
		}
		if m.focus == sessionPane && m.sessions.Searching() {
			break
		}
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Refresh) && m.agent != nil:
			return m, m.apply(event.Refresh{})
		case m.focus == agentPane && (key.Matches(msg, keys.Enter) || key.Matches(msg, keys.Right)):
			m.setFocus(sessionPane)
			return m, nil
		case m.focus == sessionPane && (key.Matches(msg, keys.Enter) || key.Matches(msg, keys.Here)) && m.noResume[m.agent.Name()] != "":
			// Stay open: the exec would fail after the terminal is handed over.
			m.status.Error(fmt.Errorf("%s not found on PATH", m.noResume[m.agent.Name()]))
			return m, nil
		case m.focus == sessionPane && key.Matches(msg, keys.Enter) && m.terminal != nil:
			if s, ok := m.sessions.Selected(); ok {
				busy := m.status.Busy("opening" + m.theme.Glyph.Ellipsis)
				return m, tea.Batch(busy, openTab(m.terminal, s, m.agent.ResumeCommand(s)))
			}
			return m, nil
		case m.focus == sessionPane && (key.Matches(msg, keys.Enter) || key.Matches(msg, keys.Here)):
			if s, ok := m.sessions.Selected(); ok {
				m.launch = &Launch{Dir: s.Dir, Argv: m.agent.ResumeCommand(s), Title: s.Title}
				return m, tea.Quit
			}
			return m, nil
		case m.focus == sessionPane && key.Matches(msg, keys.Bookmark):
			if s, ok := m.sessions.Selected(); ok {
				return m, bookmark(m.store, s, !s.Bookmarked)
			}
			return m, nil
		case m.focus == sessionPane && key.Matches(msg, keys.Export) && m.agent != nil:
			if s, ok := m.sessions.Selected(); ok {
				m.openPicker(s)
			}
			return m, nil
		case m.focus == sessionPane && key.Matches(msg, keys.Left) && !m.sessions.Filtered():
			m.setFocus(agentPane)
			return m, nil
		case m.focus == agentPane && key.Matches(msg, keys.Left):
			return m, nil
		}
	}

	var cmd tea.Cmd
	if m.focus == agentPane {
		m.agents, cmd = m.agents.Update(msg)
	} else {
		m.sessions, cmd = m.sessions.Update(msg)
		m.syncDetails()
	}
	return m, cmd
}

// apply carries out what a command asked for.
func (m *model) apply(e event.Event) tea.Cmd {
	switch e := e.(type) {
	case event.ThemeChanged:
		m.setTheme(theme.Get(e.Name, m.env))
		if !e.Preview {
			m.saved = e.Name
			return m.status.OK(themeSaved(e.Name, m.env))
		}
	case event.Refresh:
		if m.agent == nil {
			return nil
		}
		busy := m.status.Busy("refreshing" + m.theme.Glyph.Ellipsis)
		return tea.Batch(busy, refresh(m.store, m.agent), findAgents(m.sources, m.lookPath))
	case event.ShowHelp:
		m.help = strings.Split(strings.TrimSuffix(e.Text, "\n"), "\n")
		m.helpTop = 0
		m.status.SetHelp(helpViewHints()...)
	case event.Quit:
		return tea.Quit
	default:
		m.status.Error(fmt.Errorf("unknown event %T", e))
	}
	return nil
}

// helpKey handles a key while help is shown; other keys are ignored.
func (m *model) helpKey(msg tea.KeyMsg) {
	switch msg.String() {
	case "esc":
		m.help = nil
		m.setFocus(m.focus)
	case "up":
		m.helpTop = max(m.helpTop-1, 0)
	case "down":
		m.helpTop = min(m.helpTop+1, max(len(m.help)-m.bodyHeight(), 0))
	}
}

func (m *model) setTheme(t theme.Theme) {
	m.theme = t
	if m.paint != nil {
		m.paint(t.Background)
	}
	m.agents.SetTheme(t)
	m.sessions.SetTheme(t)
	m.details.SetTheme(t)
	m.status.SetTheme(t)
	m.bar.SetTheme(t)
	m.picker.SetTheme(t)
}

func (m *model) selectAgent(name string) tea.Cmd {
	for _, src := range m.sources {
		if src.Name() == name {
			m.agent = src
		}
	}
	m.sessions.ResetCursor()
	m.loadSessions()
	busy := m.status.Busy("refreshing" + m.theme.Glyph.Ellipsis)
	return tea.Batch(busy, refresh(m.store, m.agent))
}

// themeSaved reports a saved theme. Without truecolor or 256 colors every
// theme looks the same, so it says why nothing changed.
func themeSaved(name string, env theme.Env) string {
	if !env.Depth.Paints() {
		return fmt.Sprintf("theme %q (colors need truecolor or 256)", name)
	}
	return fmt.Sprintf("theme %q", name)
}

func (m *model) setFocus(p pane) {
	m.focus = p
	m.agents.SetFocused(p == agentPane)
	m.sessions.SetFocused(p == sessionPane)
	if p == agentPane {
		m.status.SetHelp(agentHints()...)
	} else {
		m.status.SetHelp(sessionHints(m.terminal != nil)...)
	}
}

func (m *model) loadAgents() {
	counts, err := m.store.Counts()
	if err != nil {
		m.status.Error(err)
	}
	var list []agentlist.Agent
	for _, src := range m.sources {
		list = append(list, agentlist.Agent{Name: src.Name(), Count: counts[src.Name()], Missing: m.noResume[src.Name()] != ""})
	}
	m.agents.SetAgents(list)
}

func (m *model) loadSessions() {
	rows, err := m.store.List(m.agent.Name())
	if err != nil {
		m.status.Error(err)
	}
	m.sessions.SetSessions(rows)
	m.syncDetails()
}

func (m *model) syncDetails() {
	if s, ok := m.sessions.Selected(); ok {
		m.details.Show(s, m.agent.ResumeCommand(s), m.noResume[m.agent.Name()])
	} else {
		m.details.Clear()
	}
}

// openPicker asks where session s goes: a file, or any agent on PATH, in
// the agents pane's order.
func (m *model) openPicker(s session.Session) {
	items := []picker.Item{{Label: "Save to file"}}
	for _, src := range m.sources {
		if slices.Contains(m.installed, src.Name()) {
			items = append(items, picker.Item{Label: "Continue in " + agentlist.DisplayName(src.Name()), Agent: src.Name()})
		}
	}
	m.moving = s
	lead := fmt.Sprintf("%q %s %s", s.Title, m.theme.Glyph.Sep, agentlist.DisplayName(s.Agent))
	m.picker.Open("Move session", lead, items, m.terminal != nil)
}

// move carries out the picker's choice for m.moving.
func (m *model) move(c picker.ChoseMsg) tea.Cmd {
	s := m.moving
	if c.Item.Agent == "" {
		busy := m.status.Busy("exporting" + m.theme.Glyph.Ellipsis)
		return tea.Batch(busy, export(m.agent, s, m.saves, m.version))
	}
	target, err := findSourceIn(m.sources, c.Item.Agent)
	if err != nil {
		m.status.Error(err)
		return nil
	}
	busy := m.status.Busy("preparing handoff" + m.theme.Glyph.Ellipsis)
	return tea.Batch(busy, prepareHandoff(m.agent, target, s, m.exports, m.handoffs, m.version, c.Here))
}

func findSourceIn(sources []session.Source, name string) (session.Source, error) {
	for _, src := range sources {
		if src.Name() == name {
			return src, nil
		}
	}
	return nil, fmt.Errorf("unknown agent %q", name)
}
