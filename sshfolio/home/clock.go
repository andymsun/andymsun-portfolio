package home

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Only the visible exhibit gets a clock. Opening the index, project notes or
// another room pauses it. A pending frame belongs to its original exhibit.
type timed interface {
	running() bool
	advance(seconds float64)
}

type Frame struct {
	owner timed
	since time.Time
}

func (m *Model) playing() timed {
	if m.notes || m.searching {
		return nil
	}
	if ex, ok := m.exhibits[m.id].(timed); ok && ex.running() {
		return ex
	}
	return nil
}

func (m *Model) Schedule() tea.Cmd {
	if m.pending {
		return nil
	}
	ex := m.playing()
	if ex == nil {
		return nil
	}
	m.pending = true
	start := time.Now()
	delay := 100 * time.Millisecond
	if b, ok := ex.(*brewer); ok && b.stage == taste {
		delay = time.Second
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return Frame{ex, start} })
}

func (m *Model) Step(f Frame) tea.Cmd {
	m.pending = false
	if m.playing() == f.owner {
		f.owner.advance(min(0.4, time.Since(f.since).Seconds()))
	}
	return m.Schedule()
}
