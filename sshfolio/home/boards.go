package home

import (
	"fmt"
	"slices"
	"strings"
)

type courtBoard struct {
	Queue   [8]int
	Playing [2][4]int
	You     int
}

type courts struct {
	ruling string
	courtBoard
	selected int
	history  []int
}

func (b *courts) day() string {
	switch b.ruling {
	case "a":
		return samples.Samoa.A[1]
	case "b":
		return samples.Samoa.Conflict[1]
	default:
		return samples.Samoa.Original[1]
	}
}

func (b *courts) court(i int) string {
	if i == 0 {
		return "court 1"
	}
	if b.ruling != "" {
		return samples.Samoa.B[3]
	}
	return samples.Samoa.Original[3]
}

func (b *courts) key(k string) bool {
	switch k {
	case "left", "right", "h", "l":
		b.selected = 1 - b.selected
	case "1":
		b.selected = 0
	case "2", "4":
		if "court "+k == b.court(1) {
			b.selected = 1
		}
	case "enter", " ":
		team := b.Playing[b.selected]
		b.Playing[b.selected] = [4]int(b.Queue[:4])
		copy(b.Queue[:4], b.Queue[4:])
		copy(b.Queue[4:], team[:])
		b.history = append(b.history, b.selected)
	case "u":
		n := len(b.history)
		if n == 0 {
			return true
		}
		b.selected, b.history = b.history[n-1], b.history[:n-1]
		team := b.Playing[b.selected]
		b.Playing[b.selected] = [4]int(b.Queue[4:])
		copy(b.Queue[4:], b.Queue[:4])
		copy(b.Queue[:4], team[:])
	case "r":
		*b = courts{courtBoard: samples.Courts, ruling: b.ruling}
	default:
		return false
	}
	return true
}

func (b *courts) view(c *palette, w, h int) view {
	number := func(n int) string {
		if n == b.You {
			return c.pick + "you" + c.ink
		}
		return fmt.Sprintf(" %02d", n)
	}
	var lines []string
	if h >= 14 {
		lines = append(lines, c.accent+"open gym"+c.muted+"   sample · doubles")
		if w >= 54 && h >= 17 {
			lines = append(lines, wrap(pages["courts"].Body[0], w)...)
		}
		lines = append(lines, "")
	}
	when := b.day() + " 6 pm"
	if b.ruling != "" && w >= 32 {
		when += " · court 2 → 4"
	}
	lines = append(lines, c.accent+when)
	note := "one group ahead of you. finish two games to play."
	if pos := slices.Index(b.Queue[:], b.You); pos >= 0 && pos < 4 {
		note = "you’re up next, whichever court finishes first."
	}
	for i, team := range b.Playing {
		label := "  " + b.court(i) + " "
		if i == b.selected {
			label = c.green + "›" + label[1:] + c.ink
		}
		if w < 26 {
			label = strings.Replace(label, "court ", "", 1)
		}
		lines = append(lines, label+number(team[0])+number(team[2])+" │"+number(team[1])+number(team[3]))
		if slices.Contains(team[:], b.You) {
			var others []string
			for _, n := range team {
				if n != b.You {
					others = append(others, fmt.Sprintf("%02d", n))
				}
			}
			note = "you’re on " + b.court(i) + " with " + strings.Join(others, ", ") + "."
		}
	}
	if h >= 10 {
		lines = append(lines, "")
	}
	var waiting []string
	for i, n := range b.Queue {
		if i == 4 {
			waiting = append(waiting, "·")
		}
		waiting = append(waiting, number(n))
	}
	if h >= 6 {
		lines = append(lines, wrap("waiting  "+strings.Join(waiting, " "), w)...)
	}
	if h >= 10 {
		lines = append(lines, "")
	}
	lines = append(lines, c.green+"↵ finish "+b.court(b.selected))
	lines = append(lines, wrap(note, w)...)
	hint := "←→ court   ↵ finish   u undo   e edit notice   r reset   n notes"
	if w < 69 {
		hint = "←→ court  ↵ finish  u undo  r reset  esc"
	}
	if w < 41 {
		hint = "←→  ↵  u undo  esc"
	}
	return view{lines: lines, footer: hint}
}

type sampleResponse struct {
	Link     *bool
	Citation *string
	Repeal   bool
}

func (record sampleResponse) checks(code string) [3]bool {
	return [3]bool{
		record.Link == nil || *record.Link,
		record.Citation == nil || *record.Citation == "TEST "+code,
		!record.Repeal,
	}
}

func inspect(code string) string {
	record := samples.Lawvics.Changes[code]
	ok := record.checks(code)
	if !ok[0] {
		return "the sample link failed."
	}
	if !ok[1] {
		return "expected TEST " + code + ", got “" + *record.Citation + "”."
	}
	if !ok[2] {
		return "a link can work after a rule is repealed."
	}
	return ""
}

type audit struct {
	states      []string
	at, checked int
}

func newAudit() *audit {
	a := &audit{}
	for _, row := range samples.Lawvics.Tiles {
		for _, code := range strings.Fields(row) {
			if code != ".." {
				a.states = append(a.states, code)
			}
		}
	}
	return a
}

func (a *audit) review() {
	for i := 1; i <= a.checked; i++ {
		n := (a.at + i) % a.checked
		if inspect(a.states[n]) != "" {
			a.at = n
			return
		}
	}
}

func (a *audit) key(k string) bool {
	n := len(a.states)
	switch k {
	case "left", "h":
		a.at = (a.at + n - 1) % n
	case "right", "l":
		a.at = (a.at + 1) % n
	case "enter", " ":
		if a.checked == n {
			a.review()
			break
		}
		a.at = a.checked
		a.checked = min(n, a.checked+10)
		for i := a.at; i < a.checked; i++ {
			if inspect(a.states[i]) != "" {
				a.at = i
				break
			}
		}
	case "i":
		a.at = slices.Index(a.states, "IL")
		a.checked = max(a.checked, (a.at/10+1)*10)
	case "f":
		a.review()
	case "r":
		a.at, a.checked = 0, 0
	default:
		return false
	}
	return true
}

func (a *audit) view(c *palette, w, h int) view {
	held := 0
	for _, code := range a.states[:a.checked] {
		if inspect(code) != "" {
			held++
		}
	}
	var lines []string
	if h >= 10 {
		lines = append(lines, c.muted+"synthetic records · no legal answers")
		if h >= 17 {
			lines = append(lines, "")
		}
	}
	lines = append(lines, c.accent+fmt.Sprintf("%d/50 checked · %d flagged", a.checked, held))
	if w >= 48 && h >= 18 {
		i := 0
		for _, row := range samples.Lawvics.Tiles {
			line := ""
			for _, code := range strings.Fields(row) {
				if code == ".." {
					line += "    "
					continue
				}
				mark, ink := "·", c.muted
				if i < a.checked {
					mark, ink = "✓", c.green
					if inspect(code) != "" {
						mark, ink = "!", c.accent
					}
				}
				if i == a.at {
					ink = c.pick
					if c.pick == "" {
						mark = ">"
					}
				}
				line += ink + mark + code + c.ink + " "
				i++
			}
			lines = append(lines, line)
		}
	}
	code := a.states[a.at]
	msg := inspect(code)
	if a.at >= a.checked {
		msg = fmt.Sprintf("waiting for batch %d.", a.at/10+1)
	} else if msg == "" {
		msg = "passed all three. you’d still have to read it."
	}
	action := fmt.Sprintf("↵ check batch %d", a.checked/10+1)
	if a.checked == len(a.states) {
		action = "↵ review flags"
	}
	if h >= 17 {
		lines = append(lines, "")
	}
	lines = append(lines, c.green+action)
	if a.at < a.checked {
		labels := []string{"link", "citation format", "repeal"}
		for i, ok := range samples.Lawvics.Changes[code].checks(code) {
			mark := "✓ "
			if !ok {
				mark = "! "
			}
			labels[i] = mark + labels[i]
		}
		lines = append(lines, wrap(strings.Join(labels, "   "), w)...)
	}
	lines = append(lines, wrap(code+" · "+msg, w)...)
	lines = append(lines, wrap(c.accent+"e  get 2/2 with a wrong answer", w)...)
	hint := "i illinois   ← → inspect   ↵ check ten   f flag   n notes   esc"
	if w < 69 {
		hint = "i illinois  ↵ check  f flag  r reset  esc"
	}
	if w < 42 {
		hint = "i IL  ↵  f flag  e test  esc"
	}
	return view{lines: lines, footer: hint}
}
