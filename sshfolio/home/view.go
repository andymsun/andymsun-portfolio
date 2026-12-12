package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

var chicago, _ = time.LoadLocation("America/Chicago")

func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func wrap(s string, w int) []string {
	return strings.Split(ansi.Wrap(s, max(1, w), ""), "\n")
}

// Keep the prompt and the exit key visible even when there's no room for art.
func (m *Model) space() (int, int) {
	switch {
	case !m.searching && (m.id == "home" || m.id == "projects") && m.height <= len(pages[m.id].Items)+1:
		return 0, max(1, m.height-1)
	case m.height >= 11:
		return 2, m.height - 4
	case m.height >= 6:
		return 1, m.height - 2
	case m.height >= 2:
		return 0, m.height - 1
	default:
		return 0, 1
	}
}

func (m *Model) contentWidth() int {
	if m.width < 30 {
		return m.width
	}
	if m.width < 60 {
		return m.width - 2
	}
	return min(m.width-4, 124)
}

type view struct {
	wide   bool
	lines  []string
	cursor int
	footer string
}

func (m *Model) item(text string, i, selected, w int) string {
	c := m.colors
	mark := fmt.Sprintf(" %02d  ", i+1)
	if selected == i {
		mark = fmt.Sprintf("›%02d  ", i+1)
		if w >= ansi.StringWidth(text)+9 {
			text = fit(text, w-8) + " ↵ "
		}
		return c.pick + fit(mark+text, w) + c.ink
	}
	return c.muted + mark + c.ink + text
}

func (m *Model) welcome(w, h int) view {
	p := pages["home"]
	c := m.colors
	var left []string
	if c.profile <= termenv.ANSI256 && w >= 68 && h >= 14 {
		width := min(w*54/100, w-34, h*200/76)
		height := min(h, (width*76+100)/200)
		flags := m.papers.flags()
		if m.art == nil || m.artFlags != flags {
			m.artFlags = flags
			desk := drawDesk(width, 2*height)
			desk.addPapers(flags)
			m.art = desk.rows(m.colors)
		}
		left = m.art
		w -= width + 3
	}
	var right []string
	if h > len(p.Items) {
		right = append(right, c.ink+p.Title+c.accent+" ▌")
	}
	if h >= len(p.Items)+4 {
		if h >= 15 {
			right = append(right, "")
		}
		if w < 30 {
			right = append(right, c.muted+"uchicago · cs + math", c.muted+"queens → chicago")
		} else {
			for _, s := range p.Body[:2] {
				right = append(right, c.muted+s)
			}
		}
	}
	if h >= 13 && w >= 26 {
		right = append(right, "")
		copy := p.Body[2]
		if m.papers.hasCup() && m.papers.hasTicket() {
			copy = "i know what time dinner is. let me move my coffee."
			if m.papers.brew.seconds() >= 86400 {
				copy = "the coffee’s cold. the dinner slip is exactly where i left it."
			}
		}
		for _, s := range wrap(copy, w) {
			right = append(right, c.muted+s)
		}
	}
	if h > len(right)+len(p.Items) {
		right = append(right, "")
	}
	gap := 1
	if h >= len(right)+len(p.Items)*2-1 && len(left) > 0 {
		gap = 2
	}
	cur := len(right) + m.selected*gap
	for i, id := range p.Items {
		if gap == 2 && i > 0 {
			right = append(right, "")
		}
		right = append(right, m.item(pages[id].Label, i, m.selected, w))
	}
	if len(left) == 0 {
		return view{lines: right, cursor: cur}
	}
	return view{lines: right, cursor: cur}.beside(left, m.contentWidth()-w-3)
}

// Vertically center two columns while keeping the selected row in view.
func (v view) beside(art []string, width int) view {
	rows := make([]string, max(len(art), len(v.lines)))
	start := (len(rows) - len(v.lines)) / 2
	for i := range rows {
		y := i - (len(rows)-len(art))/2
		if y >= 0 && y < len(art) {
			rows[i] = art[y] + "   "
		} else {
			rows[i] = strings.Repeat(" ", width+3)
		}
		if j := i - start; j >= 0 && j < len(v.lines) {
			rows[i] += v.lines[j]
		}
	}
	v.cursor += start
	v.lines = rows
	return v
}

func (m *Model) page(w, h int) view {
	p := pages[m.id]
	c := m.colors
	var lines []string
	add := func(style, text string) {
		for _, s := range wrap(text, w) {
			lines = append(lines, style+s)
		}
	}
	switch m.id {
	case "plain":
		text, _ := Read("plain")
		add(c.ink, text)
	case "help":
		add(c.accent, "the short version")
		for _, s := range []string{
			"↑ ↓ or j k   move  ·  enter to open  ·  1–9 jump",
			"/   quick index  ·  tab completes  ·  ctrl+p/n history",
			"esc   one step back  ·  ctrl+l desk  ·  ctrl+d leave",
			"pgup / pgdn   scroll  ·  home / end   first / last line",
			"",
			"type a question or a command. try these.",
			"who are you?     why ssh?     cat resume.md",
			"/projects     /research     /coffee     /contact",
			"",
			":   portfolio terminal · ls, cat, grep, cd, history",
			"/plain   one column, no art",
			"/classic   the original terminal  ·  /home comes back",
			SSH + " resume   read from your own shell",
		} {
			add(c.ink, s)
		}
	case "status":
		add(c.accent, "this session")
		add(c.ink, fmt.Sprintf("%d × %d · %s", m.width, m.height, m.colors.profile.Name()))
		add(c.muted, "command history stays in this connection.")
	case "web", "espresso":
		add(c.accent, p.Label)
		add(c.ink, "")
		if m.id == "espresso" {
			add(c.ink, "the Series 1 and Opus 2 live in the browser. grind, tamp, pull a shot and carry it over to tonic.")
			add(c.green, "https://andymsun.com/editor.html#machine")
			add(c.ink, "")
			add(c.ink, "for a hand brew right here, type /coffee.")
		} else {
			add(c.green, "https://andymsun.com")
		}
	default:
		add(c.accent, p.Title)
		if p.ID == "resume" || p.ID == "contact" {
			for _, s := range contacts() {
				add(c.green, s)
			}
		}
		if h > 9 {
			lines = append(lines, "")
		}
		for i, s := range p.Body {
			if i > 0 {
				lines = append(lines, "")
			}
			add(c.ink, s)
		}
		if p.ID == "projects" {
			if m.typing.completed {
				add(c.green, "ok. you used it too.")
			} else {
				add(c.green, "t  type the last line")
			}
		}
		if p.ID == "research" {
			lines = append(lines, "")
			add(c.green, "e  try to write a wrong answer that scores 2/2")
		}
		if p.ID == "why" {
			lines = append(lines, "")
			add(c.green, SSH)
		}
		for _, e := range p.Entries {
			lines = append(lines, "")
			add(c.accent, e.Name)
			if e.Role != "" {
				add(c.green, e.Role+" · "+e.Date)
			}
			add(c.ink, e.Detail)
		}
		if p.ID != "contact" {
			for _, l := range p.Links {
				lines = append(lines, "")
				add(c.muted, l.Text)
				add(c.green, l.address())
			}
		}
	}
	if p.ID == "projects" && len(lines)+len(p.Items) > h {
		lines = nil
		if h > len(p.Items) {
			lines = append(lines, c.accent+p.Title)
		}
	}
	if len(p.Items) > 0 && h > 9 && (p.ID != "projects" || len(lines)+len(p.Items) < h) {
		lines = append(lines, "")
	}
	cur := len(lines) + m.selected
	for i, id := range p.Items {
		it := pages[id]
		title := it.Label
		if p.ID == "projects" && w >= 55 {
			title = fit(title, 24) + it.Hint
		}
		lines = append(lines, m.item(title, i, m.selected, w))
	}
	return view{lines: lines, cursor: cur}
}

func (m *Model) promptLine(w int, prefix string) string {
	c := m.colors
	input := []rune(m.input.Value() + " ")
	pos := m.input.Position()
	first := pos
	for first > 0 && ansi.StringWidth(string(input[first-1:pos])) <= w-len(prefix)-2 {
		first--
	}
	caret := string(input[pos])
	if c.profile == termenv.Ascii {
		caret = "|" + caret
	}
	return c.accent + prefix + c.ink + string(input[first:pos]) + c.pick + caret + c.ink + string(input[pos+1:])
}

func (m *Model) commands(w, h int) view {
	lines := []string{m.promptLine(w, "~/ ")}
	if cmd, args := splitLine(m.input.Value()); cmd == "check" {
		lines = append(lines, "")
		lines = append(lines, wrap(m.colors.green+checkDraft(args), w)...)
		lines = append(lines, wrap("write a wrong answer that scores 2/2. these checks look for two phrases.", w)...)
		return view{lines: lines, footer: "type after check · enter to keep · esc back"}
	}
	if len(m.matches) == 0 {
		msg := "no match. try /coffee, /research or /contact."
		if m.cupCode {
			msg = "incomplete cup. copy the full c1 code."
		}
		if m.recipeCode {
			msg = "invalid recipe. paste the complete v1 code from a receipt."
		}
		lines = append(lines, wrap(msg, w)...)
	} else {
		if h > 8 {
			lines = append(lines, "")
		}
		n := min(h-len(lines), len(m.matches))
		start := max(0, min(len(m.matches)-n, m.choice-n/2))
		for i := start; i < start+n; i++ {
			id := m.matches[i]
			title := "/" + id
			if w > 26 {
				title = fit(title, 14) + pages[id].Label
			}
			if m.cupCode {
				title = fmt.Sprintf("pick up cup · %d sips", len(m.carried.sips))
				if m.carried.slot >= 0 {
					title += " + dinner slip"
				}
			}
			if m.recipeCode {
				title = fmt.Sprintf("repeat %d g / %d g", m.replay.dose, m.replay.water)
			}
			lines = append(lines, m.item(title, i, m.choice, w))
		}
	}
	return view{lines: lines, footer: "↑↓ select   tab complete   enter open   esc cancel"}
}

func (m *Model) body(h int) view {
	w := m.contentWidth()
	if m.searching {
		return m.commands(min(68, w), h)
	}
	if m.id == "home" {
		return m.welcome(w, h)
	}
	if m.id == "tapdance" {
		return m.typing.view(m.colors, min(72, w), h)
	}
	if m.id == "terminal" {
		return m.terminalView(min(72, w))
	}
	if ex := m.exhibits[m.id]; ex != nil && !m.notes {
		return ex.view(m.colors, min(w, 72), h)
	}
	if w >= 106 && h >= 20 && m.colors.profile <= termenv.ANSI256 {
		id := m.id
		switch id {
		case "projects":
			id = pages[id].Items[m.selected]
		case "about", "research", "why", "contact":
		default:
			id = ""
		}
		if id != "" {
			v := m.page(w-51, h)
			if len(v.lines) <= h {
				v.wide = true
				return v.beside(still(id).rows(m.colors), 48)
			}
		}
	}
	return m.page(min(w, 72), h)
}

func (m *Model) heading(w int) string {
	c := m.colors
	name := c.accent + "⌂ andy@home"
	if m.searching {
		name += "  /  quick index"
	} else if m.id != "home" {
		name += "  /  " + pages[m.id].Label
	}
	right := ""
	if m.id == "home" && w >= 29 {
		right = "/cv  /contact"
	}
	if w >= 50 {
		right = "chicago " + strings.ToLower(time.Now().In(chicago).Format("3:04 pm"))
		if w >= 65 {
			right = "/resume   /contact    " + right
		}
	}
	if m.papers.any() && m.id == "home" {
		if w >= 58 {
			right = "m papers   " + right
		} else {
			right = "m papers"
		}
		if m.papers.hasCup() && w >= 80 {
			right = fmt.Sprintf("%.0f°c   ", m.papers.brew.temperature()) + right
		}
	}
	if ansi.StringWidth(name)+ansi.StringWidth(right)+1 > w {
		return name
	}
	return fit(name, w-ansi.StringWidth(right)) + c.muted + right
}

func (m *Model) View() string {
	c := m.colors
	w := m.contentWidth()
	top, h := m.space()
	v := m.body(h)
	lines := make([]string, m.height)
	if top > 0 {
		lines[0] = m.heading(w)
	}
	if top == 2 {
		rule := c.rule + strings.Repeat("─", w)
		lines[1], lines[m.height-2] = rule, rule
	}
	offset := min(m.scroll, max(0, len(v.lines)-h))
	if m.searching {
		offset = 0
	}
	if (m.id == "home" || m.id == "projects") && !m.searching {
		offset = max(v.cursor-h+1, min(offset, v.cursor))
	}
	bodyWidth := w
	if m.searching {
		bodyWidth = min(68, w)
	} else if m.id != "home" && !v.wide {
		bodyWidth = min(w, 72)
	}
	start := top + max(0, (h-len(v.lines))/2)
	if m.searching {
		start = top
	}
	if m.id == "terminal" && !m.searching {
		start = top
		offset = max(0, len(v.lines)-h-offset)
	}
	for i := 0; i < h && offset+i < len(v.lines); i++ {
		lines[start+i] = strings.Repeat(" ", (w-bodyWidth)/2) + v.lines[offset+i]
	}
	if m.height > 1 {
		var hint string
		if time.Since(m.cancelled) < 2*time.Second {
			hint = "ctrl+c again to leave"
		} else if v.footer != "" && !m.searching {
			hint = v.footer
			if m.id == "terminal" && len(v.lines) > h && ansi.StringWidth(hint)+11 <= w {
				hint = fit(hint, w-11) + c.muted + "pgup / pgdn"
			}
		} else if m.id == "home" && !m.searching {
			switch {
			case w < 20:
				hint = "↵  /  ^D quit"
			case len(v.lines) > h:
				hint = fmt.Sprintf("%d/%d  ↑↓  ↵  ^D quit", m.selected+1, len(pages["home"].Items))
			case w < 30:
				hint = "↑↓  ↵  /  ^D quit"
			case w < 40:
				hint = "↑↓ move  ↵  /  ^D quit"
			case w < 63:
				hint = "↑↓ move  ↵ open  / index  ctrl+d quit"
			default:
				hint = "↑↓ move   ↵ open   / index   : terminal   ? help   ctrl+d quit"
			}
		} else if len(v.lines) > h && !m.searching {
			if w < 40 {
				hint = fmt.Sprintf("%d/%d  ↑↓  esc", offset+h, len(v.lines))
			} else {
				hint = fmt.Sprintf("%d–%d/%d  pgup/dn  / index  esc back", offset+1, offset+h, len(v.lines))
			}
		} else if w < 25 {
			hint = "↑↓  ↵  /  esc"
		} else if w < 56 {
			hint = "↑↓ move  ↵ open  /  esc"
			if len(pages[m.id].Items) == 0 {
				hint = "/ index   esc back"
			}
			if m.searching {
				hint = "↑↓ pick  ↵ open  esc"
			}
		} else if m.searching {
			hint = v.footer
		} else {
			hint = "/ quick index   ? help   esc back"
			if len(pages[m.id].Items) > 0 {
				hint = "↑↓ move   ↵ open   " + hint
			}
		}
		lines[m.height-1] = c.muted + hint
	}
	pad := strings.Repeat(" ", (m.width-w)/2)
	for i, line := range lines {
		lines[i] = c.ink + fit(pad+line, m.width) + c.reset
	}
	return strings.Join(lines, "\n")
}
