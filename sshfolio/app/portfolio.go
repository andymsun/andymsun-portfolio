package app

import (
	"strings"
	"time"

	"sshfolio/home"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// A connection owns its desk. The earlier terminal is created only on request.
type portfolio struct {
	desk     *home.Model
	classic  *Model
	renderer *lipgloss.Renderer
	session  Session
}

func newPortfolio(r *lipgloss.Renderer, s Session) *portfolio {
	return &portfolio{desk: home.New(r.ColorProfile(), s.Cols, s.Rows, s.Visitor), renderer: r, session: s}
}

type minute struct{}

func nextMinute() tea.Cmd {
	return tea.Every(time.Minute, func(time.Time) tea.Msg { return minute{} })
}

func (p *portfolio) Init() tea.Cmd { return tea.Batch(tea.SetWindowTitle("andy@home"), nextMinute()) }

func (p *portfolio) View() string {
	if p.classic != nil {
		return p.classic.View()
	}
	return p.desk.View()
}

func (p *portfolio) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case minute:
		return p, nextMinute()
	case tea.WindowSizeMsg:
		p.session.Cols, p.session.Rows = msg.Width, msg.Height
		p.desk.Resize(msg.Width, msg.Height)
	case home.Frame:
		return p, p.desk.Step(msg)
	case home.Classic:
		m := NewModel(p.renderer, p.session.Cols, p.session.Rows, p.session)
		m.booting = false
		m.queue = []step{raw("welcome"), sayPlain("original terminal · /home returns to the desk")}
		if msg != "classic" {
			m.queue = append(m.queue, m.handle("/"+string(msg))...)
		}
		p.classic = &m
		return p, tea.Batch(m.Init(), tea.EnableMouseCellMotion)
	case tea.KeyMsg:
		if p.classic == nil {
			return p, tea.Batch(p.desk.Key(msg), p.desk.Schedule())
		}
		if msg.Type == tea.KeyEnter && strings.TrimSpace(p.classic.in.Value()) == "/home" {
			p.classic = nil
			return p, tea.Batch(tea.SetWindowTitle("andy@home"), tea.DisableMouse)
		}
	}
	if p.classic != nil {
		model, cmd := p.classic.Update(msg)
		m := model.(Model)
		p.classic = &m
		return p, cmd
	}
	return p, nil
}
