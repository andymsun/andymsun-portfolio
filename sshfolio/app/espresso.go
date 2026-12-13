package app

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const espressoHint = "/pet   /coffee"
const welcomeLinks = "/projects   /about   /contact"

type espressoTouch struct {
	at   time.Time
	side int
}

func (t *espressoTouch) tap(now time.Time, side int) {
	if now.Sub(t.at) < 850*time.Millisecond {
		return
	}
	t.at, t.side = now, side
}

func (t espressoTouch) reaction(now time.Time) (espressoPose, bool) {
	elapsed := now.Sub(t.at)
	if elapsed < 0 || elapsed >= 850*time.Millisecond {
		return espressoPose{}, false
	}
	pose := espressoPose{look: t.side}
	if elapsed < 130*time.Millisecond {
		pose.eyes = "─"
	}
	return pose, true
}

// The viewport starts below the title and rule. Map its visible rows back
// into the transcript so scrolling never leaves an invisible click target.
func (m *Model) espressoClick(msg tea.MouseMsg) bool {
	if msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress || msg.Y < 2 || msg.Y >= 2+m.vp.Height {
		return false
	}
	row := msg.Y - 2 + m.vp.YOffset
	if m.petTop >= 0 && row >= m.petTop && row < m.petTop+6 && msg.X >= 1 && msg.X < 13 {
		m.touch.tap(time.Now(), (msg.X-1)/4-1)
		return true
	}
	y := row - m.cupTop
	if m.cupTop < 0 || y < 0 || y >= 6 {
		return false
	}
	x := msg.X - 3
	if x >= 0 && x < 12 {
		m.touch.tap(time.Now(), x/4-1)
		m.vp.SetContent(m.content())
		return true
	}
	x -= 15
	if x < 0 || m.running() || m.awaitComment {
		return false
	}
	line := ""
	if y == 5 {
		line = welcomeLinks
	}
	if y == 4 {
		line = espressoHint
	}
	for _, cmd := range strings.Fields(line) {
		if !strings.HasPrefix(cmd, "/") {
			continue
		}
		start := lipgloss.Width(line[:strings.Index(line, cmd)])
		if x < start || x >= start+len(cmd) {
			continue
		}
		if cmd == "/pet" {
			m.touch.tap(time.Now(), 0)
			m.vp.SetContent(m.content())
		} else if m.in.Value() == "" {
			m.submit(cmd)
		} else {
			m.setStatus("finish your draft first", time.Second)
		}
		return true
	}
	return false
}
