package home

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type transcript struct {
	command, result string
}

type shell struct {
	dir     string
	entries []transcript
	cleared bool
}

func pathOf(id string) string {
	if id == "home" {
		return "README.md"
	}
	if id == "tapdance" || slices.Contains(pages["projects"].Items, id) {
		return "projects/" + id + ".md"
	}
	return id + ".md"
}

func splitLine(text string) (string, string) {
	words := strings.Fields(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(text)), "/"))
	if len(words) == 0 {
		return "", ""
	}
	return words[0], strings.Join(words[1:], " ")
}

func shellCommand(text string) bool {
	cmd, args := splitLine(text)
	switch cmd {
	case "grep", "find", "tree", "history", "pwd", "check":
		return true
	case "ls", "dir":
		return args != ""
	default:
		return false
	}
}

func checkDraft(input string) string {
	text := " " + words(input) + " "
	result := []string{"saturday", "court 4"}
	total := 0
	for i, phrase := range result {
		if strings.Contains(text, " "+phrase+" ") {
			total++
			result[i] = "✓ " + phrase
		} else {
			result[i] = "× " + phrase
		}
	}
	return fmt.Sprintf("%d/2   %s", total, strings.Join(result, "   "))
}

func grep(term string) string {
	term = strings.Trim(strings.TrimPrefix(term, "-i "), "'\"")
	if term == "" {
		return "try grep badminton"
	}
	var lines []string
	for _, p := range book {
		for _, line := range strings.Split(p.text(), "\n") {
			if strings.Contains(strings.ToLower(line), term) {
				lines = append(lines, pathOf(p.ID)+"  "+line)
				break
			}
		}
	}
	if len(lines) == 0 {
		return "no matches. try grep coffee."
	}
	return strings.Join(lines, "\n")
}

func listFiles(cmd, dir, target string) string {
	if strings.HasPrefix(target, "-") {
		_, target, _ = strings.Cut(target, " ")
	}
	switch target {
	case "", ".":
	case "/", "~", "~/", "..":
		dir = ""
	case "projects", "projects/", "~/projects", "~/projects/":
		dir = "projects/"
	default:
		return "no such folder. try ls projects."
	}
	var rows []string
	if cmd != "tree" && dir == "" {
		rows = append(rows, "projects/  interactive exhibits")
	}
	for _, p := range book {
		name := pathOf(p.ID)
		if cmd != "tree" {
			if strings.HasPrefix(name, "projects/") != (dir == "projects/") {
				continue
			}
			name = strings.TrimPrefix(name, dir)
		}
		label := pages[p.ID].Label
		if p.Hint != "" {
			label += " · " + p.Hint
		}
		rows = append(rows, name+"  "+label)
	}
	return strings.Join(rows, "\n")
}

func (m *Model) remember(text string) {
	if text == "" {
		return
	}
	m.history = append(m.history, text)
	if len(m.history) > 40 {
		m.history = m.history[1:]
	}
}

func (m *Model) run(text string) tea.Cmd {
	s := &m.terminal
	entry := transcript{command: "~/" + s.dir + " $ " + text}
	cmd, args := splitLine(text)
	m.input.SetValue("")
	m.recent = 0
	m.scroll = 0
	if cmd == "" {
		return nil
	}
	switch cmd {
	case "exit", "quit", "back":
		m.back()
		return nil
	case "clear":
		s.entries = nil
		s.cleared = true
		return nil
	case "help", "?":
		entry.result = "ls projects  ·  cd projects  ·  pwd\ncat about.md  ·  grep coffee  ·  history\nopen samoa  ·  /research  ·  /coffee\nctrl+k index  ·  ctrl+l clear  ·  esc back"
	case "check":
		entry.result = checkDraft(args) + "\nthese checks look for two phrases. what did they miss?"
	case "history":
		var rows []string
		for i, h := range m.history {
			rows = append(rows, fmt.Sprintf("%2d  %s", i+1, h))
		}
		entry.result = strings.Join(rows, "\n")
	case "cd":
		switch strings.TrimSuffix(args, "/") {
		case "", "..", "~":
			s.dir = ""
		case "projects", "~/projects":
			s.dir = "projects/"
		case ".":
		default:
			entry.result = "try cd projects or open a page."
		}
	case "ls", "dir", "tree":
		entry.result = listFiles(cmd, s.dir, args)
	case "pwd":
		entry.result = "~/" + s.dir
	case "grep", "find":
		entry.result = grep(args)
	case "cat", "less":
		if p, ok := pages[find(args)]; ok {
			entry.result = p.text()
			for _, id := range p.Items {
				entry.result += "\n" + id + "  " + pages[id].Label
			}
		} else {
			entry.result = "no such page. try ls projects."
		}
	default:
		if cupPrefix.MatchString(text) {
			if snap, ok := unpack(text); ok {
				m.papers.restore(snap)
				return m.open("coffee")
			}
			entry.result = "incomplete cup. copy the full c1 code."
		} else if codePrefix.MatchString(text) {
			if r, ok := parseRecipe(text); ok {
				m.remember(text)
				m.papers.brew.repeat(r)
				return m.open("coffee")
			}
			entry.result = "invalid recipe. paste the complete v1 code from a receipt."
		} else if ids := search(text); len(ids) > 0 && query(text) != "" {
			m.remember(text)
			return m.open(ids[0])
		} else {
			entry.result = "no match. try help, ls or ctrl+k."
		}
	}
	m.remember(text)
	_, h := m.space()
	w := min(m.contentWidth(), 72)
	m.scroll = max(0, len(wrap(entry.command, w))+len(wrap(entry.result, w))-h)
	s.entries = append(s.entries, entry)
	if len(s.entries) > 24 {
		s.entries = s.entries[1:]
	}
	return nil
}

func (m *Model) shellKey(k tea.KeyMsg) tea.Cmd {
	switch k.Type {
	case tea.KeyEnter:
		return m.run(strings.TrimSpace(m.input.Value()))
	case tea.KeyCtrlK:
		if m.input.Value() == "" {
			m.begin("")
			return nil
		}
	case tea.KeyUp, tea.KeyDown, tea.KeyCtrlP, tea.KeyCtrlN:
		if k.Type == tea.KeyUp || k.Type == tea.KeyCtrlP {
			m.recent = min(len(m.history), m.recent+1)
		} else {
			m.recent = max(0, m.recent-1)
		}
		s := ""
		if m.recent > 0 {
			s = m.history[len(m.history)-m.recent]
		}
		m.input.SetValue(s)
		m.input.CursorEnd()
		return nil
	case tea.KeyPgUp, tea.KeyPgDown:
		_, h := m.space()
		maxScroll := max(0, len(m.terminalView(min(72, m.contentWidth())).lines)-h)
		delta := max(1, h-1)
		if k.Type == tea.KeyPgDown {
			delta = -delta
		}
		m.scroll = min(maxScroll, max(0, m.scroll+delta))
		return nil
	case tea.KeyTab:
		cmd, arg := splitLine(m.input.Value())
		if slices.Contains([]string{"ls", "cd", "cat", "open", "less"}, cmd) {
			if cmd == "cd" || cmd == "ls" {
				m.input.SetValue(cmd + " projects/")
			} else {
				for _, p := range book {
					path := pathOf(p.ID)
					if strings.HasPrefix(strings.ToLower(path), arg) || strings.HasPrefix(p.ID, arg) {
						m.input.SetValue(cmd + " " + strings.TrimPrefix(path, m.terminal.dir))
						break
					}
				}
			}
		} else if ids := search(m.input.Value()); len(ids) > 0 && !codePrefix.MatchString(m.input.Value()) && !cupPrefix.MatchString(m.input.Value()) {
			m.input.SetValue(ids[0])
		}
		m.input.CursorEnd()
		return nil
	}
	m.input, _ = m.input.Update(k)
	return nil
}

func (m *Model) terminalView(w int) view {
	c := m.colors
	var lines []string
	if !m.terminal.cleared {
		lines = append(lines, c.accent+"~/  portfolio files")
		lines = append(lines, wrap("try ls projects, cat about.md, grep coffee or open train.", w)...)
		lines = append(lines, wrap(c.muted+"↑↓ history · tab complete · pgup scroll · esc back", w)...)
	}
	for _, e := range m.terminal.entries {
		lines = append(lines, "")
		lines = append(lines, wrap(c.green+e.command, w)...)
		if e.result != "" {
			lines = append(lines, wrap(e.result, w)...)
		}
	}
	return view{lines: lines, footer: m.promptLine(w, "~/"+m.terminal.dir+" $ ")}
}
