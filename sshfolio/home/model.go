package home

import (
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"
)

// Classic asks the SSH session to switch to the original command line.
type Classic string
type clearNotice struct{}

type position struct {
	notes            bool
	id               string
	selected, scroll int
}

type Model struct {
	typing   *typing
	papers   *pile
	artFlags int
	cupCode  bool
	carried  pocket
	terminal shell
	position
	stack          []position
	exhibits       map[string]exhibit
	width, height  int
	colors         *palette
	art            []string
	input          textinput.Model
	searching      bool
	pending        bool
	matches        []string
	recipeCode     bool
	replay         recipe
	choice, recent int
	history        []string
	cancelled      time.Time
}

func New(profile termenv.Profile, w, h int) *Model {
	input := textinput.New()
	input.Prompt = ""
	input.CharLimit = 384
	input.Cursor.SetMode(cursor.CursorStatic)
	input.KeyMap.Paste.SetEnabled(false) // never read the server clipboard
	input.Focus()
	papers := &pile{brew: newBrewer(), dinner: newDinner()}
	m := &Model{typing: newTyping(), papers: papers, exhibits: exhibits(papers), colors: newPalette(profile), input: input}
	m.id = "home"
	m.Resize(w, h)
	return m
}

func (m *Model) Resize(w, h int) {
	m.art = nil
	m.width, m.height = min(180, max(1, w)), min(80, max(1, h))
	m.input.Width = max(1, min(68, m.contentWidth())-5)
	m.input.SetCursor(m.input.Position())
}

func (m *Model) open(id string) tea.Cmd {
	m.searching = false
	m.recent = 0
	m.input.SetValue("")
	switch id {
	case "exit":
		return tea.Quit
	case "back":
		m.back()
		return nil
	case "classic", "feedback", "inbox":
		m.stack = nil
		m.position = position{id: "home"}
		return func() tea.Msg { return Classic(id) }
	case "home":
		m.stack = nil
	default:
		if m.id == id {
			m.scroll = 0
			return nil
		}
		if len(m.stack) == 32 {
			m.stack = m.stack[1:]
		}
		m.stack = append(m.stack, m.position)
	}
	if id == "under" {
		m.papers.lifted = false
	}
	m.position = position{id: id}
	return nil
}

func (m *Model) back() {
	m.input.SetValue("")
	m.recent = 0
	if m.searching {
		m.searching = false
	} else if m.notes {
		m.notes = false
		m.scroll = 0
	} else if n := len(m.stack); n > 0 {
		m.position, m.stack = m.stack[n-1], m.stack[:n-1]
	} else {
		m.position = position{id: "home"}
	}
}

func (m *Model) begin(text string) {
	m.searching = true
	m.recent = 0
	m.input.SetValue(text)
	m.input.CursorEnd()
	m.filter()
}

func (m *Model) filter() {
	m.choice = 0
	value := strings.TrimSpace(m.input.Value())
	m.recipeCode = codePrefix.MatchString(value)
	m.cupCode = cupPrefix.MatchString(value)
	if m.cupCode {
		m.matches = nil
		if cup, ok := unpack(value); ok {
			m.carried = cup
			m.matches = []string{"coffee"}
		}
		return
	}
	if m.recipeCode {
		m.matches = nil
		if r, ok := parseRecipe(value); ok {
			m.replay = r
			m.matches = []string{"coffee"}
		}
		return
	}
	if shellCommand(value) {
		m.matches = []string{"terminal"}
		return
	}
	m.matches = search(value)
}

func (m *Model) edit(key tea.KeyMsg) tea.Cmd {
	n := len(m.matches)
	switch key.Type {
	case tea.KeyEnter:
		if n == 0 {
			return nil
		}
		id := m.matches[m.choice]
		text := strings.TrimSpace(m.input.Value())
		if shellCommand(text) {
			m.open("terminal")
			return m.run(text)
		}
		m.remember(text)
		if m.cupCode {
			m.papers.restore(m.carried)
			if m.id == "coffee" {
				m.notes = false
			}
		}
		if m.recipeCode {
			m.papers.brew.repeat(m.replay)
			if m.id == "coffee" {
				m.notes = false
			}
		}
		return m.open(id)
	case tea.KeyTab:
		if n > 0 && !m.recipeCode && !m.cupCode && !shellCommand(m.input.Value()) {
			m.input.SetValue(m.matches[m.choice])
			m.input.CursorEnd()
			m.filter()
		}
		return nil
	case tea.KeyUp, tea.KeyDown, tea.KeyShiftTab:
		if n > 0 {
			step := -1
			if key.Type == tea.KeyDown {
				step = 1
			}
			m.choice = (m.choice + step + n) % n
		}
		return nil
	case tea.KeyCtrlP, tea.KeyCtrlN:
		if key.Type == tea.KeyCtrlP {
			m.recent = min(m.recent+1, len(m.history))
		} else {
			m.recent = max(0, m.recent-1)
		}
		value := ""
		if m.recent > 0 {
			value = m.history[len(m.history)-m.recent]
		}
		m.input.SetValue(value)
		m.input.CursorEnd()
	case tea.KeyBackspace:
		if m.input.Value() == "" {
			m.searching = false
			return nil
		}
		m.input, _ = m.input.Update(key)
	default:
		m.input, _ = m.input.Update(key)
	}
	m.filter()
	return nil
}

func (m *Model) scrollBy(delta int) {
	_, h := m.space()
	last := max(0, len(m.body(h).lines)-h)
	m.scroll = min(last, max(0, min(m.scroll, last)+delta))
}

func (m *Model) Key(key tea.KeyMsg) tea.Cmd {
	if key.Type == tea.KeyCtrlD {
		return tea.Quit
	}
	if key.Type == tea.KeyCtrlC {
		if time.Since(m.cancelled) < 2*time.Second {
			return tea.Quit
		}
		m.cancelled = time.Now()
		m.searching = false
		m.input.SetValue("")
		m.recent = 0
		return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return clearNotice{} })
	}
	m.cancelled = time.Time{}
	// ESC followed immediately by a menu shortcut arrives as Alt+key.
	// Preserve Alt word navigation and pasted input in both text editors.
	if key.Alt && !key.Paste && key.Type == tea.KeyRunes && len(key.Runes) == 1 && strings.ContainsRune("123456789/?", key.Runes[0]) && m.id != "terminal" {
		m.back()
		key.Alt = false
	}
	if key.Type == tea.KeyEsc {
		if m.id == "terminal" && !m.searching && m.input.Value() != "" {
			m.input.SetValue("")
			m.recent = 0
			return nil
		}
		m.back()
		return nil
	}
	if key.Type == tea.KeyCtrlL {
		if m.id == "terminal" && !m.searching {
			return m.run("clear")
		}
		return m.open("home")
	}
	if key.Type == tea.KeyRunes {
		clean := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return ' '
			}
			if !unicode.IsPrint(r) {
				return -1
			}
			return r
		}, string(key.Runes))
		key.Runes = []rune(clean)
		if key.Paste && !m.searching && m.id != "terminal" && m.id != "tapdance" {
			m.begin("")
		}
	}
	if m.searching {
		return m.edit(key)
	}
	if m.id == "terminal" {
		return m.shellKey(key)
	}
	if m.id == "tapdance" {
		if key.Type == tea.KeyCtrlK {
			m.begin("")
			return nil
		}
		m.typing.input(key)
		return nil
	}
	if m.id == "projects" && key.String() == "t" {
		return m.open("tapdance")
	}
	// A terminal can deliver several keystrokes in one read. Never unpack
	// bracketed paste or a command such as /projects into shortcuts.
	if key.Type == tea.KeyRunes && len(key.Runes) > 1 && len(key.Runes) <= 16 && !key.Alt && strings.Trim(string(key.Runes), "123456789hjkl") == "" {
		for _, r := range key.Runes {
			if cmd := m.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}); cmd != nil {
				return cmd
			}
		}
		return nil
	}
	items := pages[m.id].Items
	_, h := m.space()
	k := key.String()
	if k == "m" && m.papers.any() && (m.id == "home" || m.id == "when2eat" || m.id == "coffee") {
		return m.open("under")
	}
	if m.id == "research" && k == "e" {
		m.begin("check ")
		return nil
	}
	if play := m.exhibits[m.id]; play != nil {
		if !m.notes {
			// The page links are only visible in the notes. Let unbound
			// arrows scroll the exhibit instead of selecting a hidden link.
			items = nil
			switch ex := play.(type) {
			case *pile:
				if k == "c" {
					return m.open("coffee")
				}
				if k == "d" {
					return m.open("when2eat")
				}
				if (k == "enter" || k == " ") && !(ex.hasTicket() && ex.hasCup()) {
					if ex.hasCup() {
						return m.open("coffee")
					}
					return m.open("when2eat")
				}
			case *brewer:
				if k == "c" && ex.stage >= taste {
					return m.open("under")
				}
			case *audit:
				if k == "e" {
					return m.open("research")
				}
			case *drafts:
				if ex.choice != "" && (k == "enter" || k == " ") {
					return m.open("courts")
				}
			case *courts:
				if k == "e" {
					return m.open("samoa")
				}
			}
		}
		if k == "n" {
			m.notes = !m.notes
			m.scroll = 0
			return nil
		}
		if !m.notes && play.key(k) {
			m.scroll = 0
			return nil
		}
	}
	switch k {
	case "/", "ctrl+k":
		m.begin("")
	case ":", "ctrl+t":
		return m.open("terminal")
	case "?":
		return m.open("help")
	case "q":
		if m.id == "home" {
			return tea.Quit
		}
		m.back()
	case "enter", " ":
		if len(items) > 0 {
			return m.open(items[m.selected])
		}
	case "pgdown", "pgup", "home", "end":
		step := max(1, h-1)
		m.scrollBy(map[string]int{"pgdown": step, "pgup": -step, "home": -10000, "end": 10000}[k])
	case "up", "k", "shift+tab", "down", "j", "tab":
		delta := 1
		if k == "up" || k == "k" || k == "shift+tab" {
			delta = -1
		}
		body := m.body(h)
		if len(items) == 0 || ((body.cursor >= m.scroll+h || (m.scroll > 0 && delta < 0 && m.selected == 0)) && k != "tab" && k != "shift+tab") {
			m.scrollBy(delta)
		} else {
			m.selected = (m.selected + delta + len(items)) % len(items)
			cur := m.body(h).cursor
			m.scroll = max(cur-h+1, min(m.scroll, cur))
			if m.selected == 0 && delta > 0 {
				m.scroll = 0
			}
		}
	default:
		if len(k) == 1 && k[0] >= '1' && k[0] <= '9' && int(k[0]-'1') < len(items) {
			m.selected = int(k[0] - '1')
			return m.open(items[m.selected])
		}
		if key.Type == tea.KeyRunes && !key.Alt {
			m.begin(strings.TrimPrefix(k, "/"))
		}
	}
	return nil
}
