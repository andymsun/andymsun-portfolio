package home

import (
	"fmt"

	"github.com/muesli/termenv"
)

type pile struct {
	brew     *brewer
	dinner   *dinner
	lifted   bool
	previous *deskState
}
type deskState struct {
	brew   brewer
	dinner dinner
}

func (p *pile) hasCup() bool    { return !p.brew.served.IsZero() }
func (p *pile) hasTicket() bool { return p.dinner.confirmed >= 0 }
func (p *pile) any() bool       { return p.hasCup() || p.hasTicket() }

func (p *pile) restore(c pocket) {
	if p.any() {
		p.previous = &deskState{*p.brew, *p.dinner}
	}
	p.brew.unpack(c)
	if c.slot >= 0 {
		p.dinner.confirmed, p.dinner.at = c.slot, c.slot
		p.dinner.slots[c.slot] |= 1
	}
	p.lifted = false
}

func (p *pile) key(k string) bool {
	switch k {
	case "enter", " ", "left", "right":
		if !p.hasCup() || !p.hasTicket() {
			return false
		}
		p.lifted = !p.lifted
	case "x":
		if !p.any() {
			return false
		}
		p.previous = &deskState{*p.brew, *p.dinner}
		p.dinner.confirmed = -1
		p.brew.reset()
		p.lifted = false
	case "u":
		if p.previous == nil {
			return false
		}
		*p.brew = p.previous.brew
		*p.dinner = p.previous.dinner
		p.previous = nil
		p.lifted = false
	default:
		return false
	}
	return true
}

func (p *pile) still(c *palette) []string {
	pic := picture(28, 24, 'r')
	for i := 0; i < 32; i++ {
		pic.rect(i*23%28, i*7%24, 4, 1, "mb"[i%2])
	}
	pic.oval(9, 11, 6, 6, 'm')
	pic.oval(9, 11, 5, 5, 'r')
	if p.hasTicket() {
		pic.rect(8, 6, 17, 15, 'g')
		pic.rect(8, 6, 1, 15, 'l')
		pic.rect(11, 8, 9, 2, 'f')
		pic.rect(11, 12, 12, 1, 'l')
		pic.rect(11, 14, 7, 1, 'l')
		for j := 0; j < 6; j++ {
			pic.rect(11+j*2, 17, 1, 1, 'f')
		}
	}
	if p.hasCup() {
		x := 5
		if p.hasTicket() && p.lifted {
			x = -11
		}
		pic.rect(x, 3, 17, 17, 'w')
		for j := 0; j < 8; j++ {
			pic.rect(x+2*j, 20, 1, 1, 'w')
		}
		pic.rect(x+3, 5, 10, 2, 'r')
		for j := 0; j < 4; j++ {
			pic.rect(x+3, 9+j*2, 6+j%2*5, 1, 'p')
		}
		pic.rect(x+4, 17, 10, 1, 'r')
	}
	return pic.rows(c)
}

func (p *pile) view(c *palette, w, h int) view {
	art := w >= 62 && h >= 12 && c.profile <= termenv.ANSI256
	if art {
		w -= 31
	}
	heading, msg := "the ring stays.", "pick a time in when2eat. i’ll put the slip here. then make coffee."
	action := ""
	switch {
	case p.hasCup() && p.hasTicket():
		if p.lifted {
			heading = "told you. " + dinnerTime(p.dinner.confirmed)
			msg = "all six can make it. including the person paying."
			action = "↵ put it back"
		} else {
			heading = "what time was dinner again?"
			msg = "give me a second. i wrote it down."
			if p.brew.seconds() >= 86400 {
				msg = "the coffee’s cold. i know exactly where i put the time."
			}
			action = "↵ lift the receipt"
		}
	case p.hasTicket():
		heading = dinnerTime(p.dinner.confirmed)
		msg = "six people, one time. i put the slip by the mug. try making coffee."
	case p.hasCup():
		heading = "one pour-over."
		msg = "the coffee cools while you’re away. there’s room under the receipt for a dinner slip."
		if p.brew.seconds() >= 86400 {
			msg = "the cup’s cold. the recipe still works."
		}
	case p.previous != nil:
		heading = "where was everything?"
		msg = "see, this is why i don’t clean my desk."
		action = "u undo"
	}
	lines := wrap(c.accent+heading, w)
	if p.hasCup() {
		b := p.brew
		lines = append(lines, wrap(fmt.Sprintf("%s%.1f g · %.1f°c · %s", c.green, b.remaining(), b.temperature(), sipCount(len(b.sips))), w)...)
	}
	if h >= 9 {
		lines = append(lines, "")
	}
	if action != "" {
		lines = append(lines, c.green+action)
	}
	if p.previous != nil && p.any() {
		lines = append(lines, c.green+"u  restore previous desk")
	}
	lines = append(lines, wrap(msg, w)...)
	footer := "d dinner   c coffee   esc back"
	if p.any() {
		footer += "   x clear desk"
	}
	if w < 31 && !art {
		footer = "d dinner c cup esc"
	}
	v := view{lines: lines, footer: footer}
	if art {
		v = v.beside(p.still(c), 28)
		w += 31
	}
	if p.hasCup() {
		v.lines = append(v.lines, "")
		v.lines = append(v.lines, wrap(c.muted+"paste this into / in another room. the clock keeps running.", w)...)
		v.lines = append(v.lines, wrap(c.green+"cup "+p.brew.pack(p.dinner.confirmed), w)...)
	}
	if len(v.lines) > h {
		v.footer = "↑↓ scroll  c cup  d dinner  esc"
	}
	return v
}

func (p *pile) flags() int {
	flags := 0
	if p.hasTicket() {
		flags |= 1
	}
	if p.hasCup() {
		flags |= 2
		if p.brew.temperature() <= 42 || p.brew.remaining() == 0 {
			flags |= 4
		}
	}
	return flags
}

func (p bitmap) addPapers(flags int) {
	w, h := len(p[0]), len(p)
	x, y := w*28/100+w*36/100+2, h*69/100
	if flags&4 != 0 {
		p.rect(x, y-4, 5, 3, 'd')
	}
	if flags&1 != 0 {
		p.sprite(x-6, y+5, "ggggggggg", ".lflflflfg", "..gggggggg")
	}
	if flags&2 != 0 {
		p.sprite(x-4, y+4, ".wwwwww", "wppppww", "wwppww.", "wwwww..")
	}
}
