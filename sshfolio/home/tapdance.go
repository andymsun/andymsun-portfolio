package home

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type typing struct {
	original, target string
	hits             []bool
	missed           []string
	pasted           bool
	completed        bool
}

func newTyping() *typing {
	line := pages["projects"].Body[0]
	text := line[strings.LastIndex(line, ". ")+2:]
	return &typing{original: text, target: text}
}

func (t *typing) restart(text string) {
	t.target = text
	t.hits = nil
	t.pasted = false
	t.missed = nil
}

func (t *typing) done() bool { return len(t.hits) == len(t.target) && !slices.Contains(t.hits, false) }

func (t *typing) input(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEnter:
		if !t.done() {
			return
		}
		if len(t.missed) > 0 && !t.pasted {
			t.restart(strings.Join(t.missed, " "))
		} else {
			t.restart(t.original)
		}
	case tea.KeyCtrlU:
		t.restart(t.target)
	case tea.KeyBackspace, tea.KeyDelete, tea.KeyCtrlH:
		if n := len(t.hits); n > 0 {
			t.hits = t.hits[:n-1]
			if n == 1 && t.pasted {
				t.restart(t.target)
			}
		}
	case tea.KeyRunes, tea.KeySpace:
		if msg.Paste {
			t.pasted = true
		}
		chars := msg.Runes
		if msg.Type == tea.KeySpace {
			chars = []rune{' '}
		}
		for _, r := range chars {
			i := len(t.hits)
			if i >= len(t.target) {
				break
			}
			hit := r == rune(t.target[i])
			if !hit && !t.pasted {
				start := strings.LastIndex(t.target[:i], " ") + 1
				word := strings.TrimSuffix(strings.Fields(t.target[start:])[0], ".")
				if !slices.Contains(t.missed, word) {
					t.missed = append(t.missed, word)
				}
			}
			t.hits = append(t.hits, hit)
		}
		if t.done() && t.target == t.original && !t.pasted {
			t.completed = true
		}
	}
}

func (t *typing) view(c *palette, w, h int) view {
	// The line uses single-column keys. Wrap the letters and their marks together.
	var lines []string
	var row, marks strings.Builder
	for i, r := range t.target {
		if i > 0 && i%w == 0 {
			lines = append(lines, row.String(), marks.String())
			row.Reset()
			marks.Reset()
		}
		style := c.ink
		switch {
		case i == len(t.hits):
			style = c.pick
			marks.WriteRune('^')
		case i >= len(t.hits):
			marks.WriteByte(' ')
		case t.hits[i]:
			style = c.green
			marks.WriteRune('·')
		default:
			style = c.accent
			marks.WriteRune('×')
		}
		row.WriteString(style)
		row.WriteRune(r)
	}
	lines = append(lines, row.String(), marks.String())
	msg := "type the line above. backspace fixes a letter."
	short := "^U clear   esc back"
	if t.done() {
		msg = "well. you just used it."
		short = "↵ again   esc back"
		if t.target != t.original {
			msg = "got it."
		}
		if t.pasted {
			msg = "pasted. enter to try the line yourself."
			short = "pasted · ↵ retry  esc"
		} else if len(t.missed) > 0 {
			msg += " ↵ practice “" + strings.Join(t.missed, " ") + "”"
			short = "↵ retry " + strings.Join(t.missed, " ") + "  esc"
		} else {
			msg += " ↵ whole line again"
		}
	} else if slices.Contains(t.hits, false) {
		msg = "the × marks the part to fix."
		short = "× fix   ^U clear   esc"
	}
	if len(lines) > h {
		at := min(2*(len(t.hits)/w), len(lines)-2)
		return view{lines: lines[at : at+2], footer: short}
	}
	message := wrap(msg, w)
	if len(lines)+len(message) > h {
		return view{lines: lines, footer: short}
	}
	space := h - len(lines) - len(message)
	var intro []string
	if space > 0 {
		intro = append(intro, c.accent+"tapdance")
	}
	if h >= 12 {
		lead := pages["tapdance"].Body[0]
		if t.target != t.original {
			lead = "same test. just the words you had to fix."
		}
		if s := wrap(lead, w); len(s)+3 <= space {
			intro = append(intro, s...)
		}
	}
	if len(intro)+2 <= space {
		intro = append(intro, "")
		lines = append(lines, "")
	}
	lines = append(append(intro, lines...), message...)
	hint := "ctrl+u clear   ctrl+k index   esc back"
	if w < 39 {
		hint = "^U clear   esc back"
	}
	return view{lines: lines, footer: hint}
}
