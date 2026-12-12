package home

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

//go:embed samples.json
var sampleJSON []byte

var samples struct {
	Courts  courtBoard
	Lawvics struct {
		Tiles   []string
		Changes map[string]sampleResponse
	}
	Dinner struct {
		People      [6]string
		Days, Hours [5]string
		Slots       [25]uint8
	}
	Samoa struct {
		Original, A, B, Conflict [4]string
		Steps, Notes             [5]string
	}
}

func init() {
	if err := json.Unmarshal(sampleJSON, &samples); err != nil {
		panic(err)
	}
}

type exhibit interface {
	key(string) bool
	view(*palette, int, int) view
}

func exhibits(papers *pile) map[string]exhibit {
	board := &courts{courtBoard: samples.Courts}
	return map[string]exhibit{
		"coffee":   papers.brew,
		"under":    papers,
		"courts":   board,
		"lawvics":  newAudit(),
		"train":    &train{t: cue, cut: "a", divider: 50},
		"when2eat": papers.dinner,
		"samoa":    &drafts{board: board},
	}
}

type dinner struct {
	slots         [25]uint8
	at, confirmed int
}

const everyone = 1<<6 - 1

func newDinner() *dinner {
	return &dinner{slots: samples.Dinner.Slots, at: 12, confirmed: -1}
}

func (d *dinner) key(k string) bool {
	x, y := d.at%5, d.at/5
	switch k {
	case "right", "l":
		d.at = y*5 + (x+1)%5
	case "left", "h":
		d.at = y*5 + (x+4)%5
	case "down", "j":
		d.at = (y+1)%5*5 + x
	case "up", "k":
		d.at = (y+4)%5*5 + x
	case " ":
		d.slots[d.at] ^= 1
		if d.confirmed == d.at {
			d.confirmed = -1
		}
	case "enter":
		switch {
		case d.confirmed == d.at:
			d.confirmed = -1
		case d.slots[d.at] == everyone:
			d.confirmed = d.at
		case slices.Contains(d.slots[:], everyone):
			d.at = slices.Index(d.slots[:], everyone)
		case d.slots[d.at] == everyone-1:
			d.slots[d.at] |= 1
		default:
			d.at = slices.Index(d.slots[:], everyone-1)
		}
	case "r":
		*d = *newDinner()
	default:
		return false
	}
	return true
}

func dinnerTime(i int) string {
	return samples.Dinner.Days[i%5] + " " + samples.Dinner.Hours[i/5] + " pm"
}

func (d *dinner) view(c *palette, w, h int) view {
	mask := d.slots[d.at]
	free := bits.OnesCount8(mask)
	label := fmt.Sprintf("%s · %d/6", dinnerTime(d.at), free)
	msg := fmt.Sprintf("%d would miss dinner.", 6-free)
	action := "find all six"
	switch {
	case d.confirmed == d.at:
		action, msg = "undo dinner", "dinner’s on. i put the slip by the mug. m opens it."
	case mask == everyone:
		action, msg = "confirm dinner", "wait, everyone can make it??"
	case !slices.Contains(d.slots[:], everyone):
		near := slices.Index(d.slots[:], everyone-1)
		action, msg = "show closest", "no overlap. could you make "+dinnerTime(near)+"?"
		if near == d.at {
			action = "count me in"
		}
	case mask&2 == 0:
		msg = "the person paying can’t come."
	case mask == everyone-1:
		msg = "you’re the only one missing."
	}
	lines := []string{}
	if h >= 14 {
		lines = append(lines, c.accent+"when2eat"+c.muted+"   sample week · chicago time")
		if w >= 49 && h >= 17 {
			lines = append(lines, wrap(pages["when2eat"].Body[0], w)...)
		}
		lines = append(lines, "")
	}
	lines = append(lines, c.accent+label)
	if h >= 8 && w >= 20 {
		size := min(6, (w-5)/5)
		heading := c.muted + "pm   "
		for _, day := range samples.Dinner.Days {
			heading += fit(day, size)
		}
		lines = append(lines, heading)
		for row, hour := range samples.Dinner.Hours {
			line := c.muted + fit(hour, 5)
			for col := 0; col < 5; col++ {
				i := row*5 + col
				n := bits.OnesCount8(d.slots[i])
				num := fmt.Sprint(n)
				ink := c.muted
				if n >= 4 {
					ink = c.ink
				}
				if n == 6 {
					ink = c.green
				}
				text := " " + num + " "
				if d.confirmed == i {
					text = "✓" + num + " "
				}
				if i == d.at {
					ink = c.pick
					text = "[" + num + "]"
				}
				line += ink + text + c.ink + strings.Repeat(" ", size-3)
			}
			lines = append(lines, line)
		}
	}
	lines = append(lines, c.green+"↵ "+action)
	if note := wrap(msg, w); h >= len(lines)+len(note) {
		lines = append(lines, note...)
	}
	if h > len(lines)+1 {
		var guests []string
		for i, name := range samples.Dinner.People {
			if mask&(1<<i) == 0 {
				guests = append(guests, c.muted+"× "+name)
			} else {
				guests = append(guests, c.green+"✓ "+name)
			}
		}
		names := wrap(strings.Join(guests, "   "), w)
		if len(lines)+len(names) <= h {
			lines = append(lines, names...)
		}
	}
	hint := "arrows move   space change availability   r reset   n notes   esc back"
	if w < 70 {
		hint = "arrows move · space edit · r reset · esc"
	}
	if w < 41 {
		hint = "↑↓←→  space edit  esc"
	}
	return view{lines: lines, footer: hint}
}

type drafts struct {
	board  *courts
	step   int
	choice string
}

func (d *drafts) decide(choice string) {
	d.choice = choice
	d.board.ruling = choice
	d.board.selected = 1
}

func (d *drafts) key(k string) bool {
	if d.step == 4 && d.choice == "" {
		switch k {
		case "a", "left":
			d.decide("a")
			return true
		case "b", "right":
			d.decide("b")
			return true
		case "enter", " ":
			return true
		}
	}
	switch k {
	case "left", "h":
		d.step = (d.step + 4) % 5
	case "right", "l", "enter", " ":
		d.step = (d.step + 1) % 5
	case "u":
		if d.choice == "" {
			return false
		}
		d.decide("")
		return true
	case "r":
		d.decide("")
		d.step = 0
	default:
		return false
	}
	d.choice = ""
	return true
}

func (d *drafts) view(c *palette, w, h int) view {
	s := samples.Samoa
	right := s.B
	if d.step == 4 {
		right = s.Conflict
	}
	lines := []string{}
	if h >= 13 {
		lines = append(lines, c.accent+"SAMOA"+c.muted+"   illustrated example")
		if h >= 16 {
			lines = append(lines, wrap(pages["samoa"].Body[0], w)...)
		}
		lines = append(lines, "")
	}
	lines = append(lines, c.green+fmt.Sprintf("%d/5  %s", d.step+1, s.Steps[d.step]))
	if h >= 13 {
		lines = append(lines, c.muted+"badminton club / announcement", "")
	}
	var parts []string
	for i, old := range s.Original {
		a, b := s.A[i], right[i]
		span := c.ink + old
		switch d.step {
		case 1:
			if a != old {
				span = c.green + a
			}
		case 2:
			if b != old {
				span = c.green + b
			} else if a != old {
				span = c.accent + old
			}
		case 3, 4:
			switch {
			case a != old && b != old && a != b:
				span = c.accent + a + " / " + b
				if d.choice == "a" {
					span = c.green + a
				}
				if d.choice == "b" {
					span = c.green + b
				}
			case a != old:
				span = c.green + a
			case b != old:
				span = c.green + b
			}
		}
		parts = append(parts, span)
	}
	lines = append(lines, wrap(strings.Join(parts, c.muted+" · "), w)...)
	msg := s.Notes[d.step]
	action := "↵ see play board · u undo"
	if d.step < 4 {
		action = "↵ " + s.Steps[d.step+1]
	} else if d.choice == "" {
		action = "a saturday  b sunday"
	} else {
		msg = "you moved open gym to " + d.board.day() + ". the players on court 2 just moved to court 4."
	}
	if h >= 13 {
		lines = append(lines, "")
	}
	if note := wrap(msg, w); h > len(lines)+len(note) {
		lines = append(lines, note...)
	}
	if h > len(lines)+1 {
		lines = append(lines, "")
	}
	lines = append(lines, c.accent+action)
	hint := "← → compare   ↵ advance   r reset   n notes   esc back"
	if w < 54 {
		hint = "← → compare  r reset  esc"
	}
	return view{lines: lines, footer: hint}
}
