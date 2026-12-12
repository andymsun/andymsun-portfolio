package home

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/muesli/termenv"
)

func brewTime(seconds float64) string {
	n := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}

func sipCount(n int) string {
	if n == 1 {
		return "1 sip"
	}
	return strconv.Itoa(n) + " sips"
}

func meter(c *palette, f float64, w int) string {
	length := min(32, w)
	filled := min(length, max(0, int(math.Round(f*float64(length)))))
	return c.accent + strings.Repeat("━", filled) + c.muted + strings.Repeat("·", length-filled)
}

func (b *brewer) ticket(c *palette, w, h int) []string {
	r, o := b.r, b.result
	pauses := "none"
	if len(r.rests) > 0 {
		var grams []string
		for _, g := range r.rests {
			grams = append(grams, strconv.Itoa(g))
		}
		pauses = strings.Join(grams, " / ") + " g"
	}
	head := "one pour-over.  /  simulated cup"
	if w < 34 {
		head = "simulated pour-over"
	}
	lines := []string{c.accent + head}
	code := wrap(c.accent+"brew "+r.code(), w)
	compact := w < 43 || h < 16
	if compact {
		lines = append(lines, code...)
	}
	lines = append(lines, c.rule+strings.Repeat("─", w))
	for _, pair := range [][2]string{
		{"beans", fmt.Sprintf("%d g · %s · grind %d", r.dose, roasts[r.roast-1], r.grind)},
		{"bloom", fmt.Sprintf("%d g · %d s", r.bloom, r.seconds)},
		{"pour", fmt.Sprintf("%d g total · %d°c · %d g/s", r.water, r.temp, r.rate)},
		{"12 s rests", pauses},
		{"ratio", fmt.Sprintf("1 : %.1f", float64(r.water)/float64(r.dose))},
		{"brew time", fmt.Sprintf("%s · %s drain", brewTime(o.Elapsed), brewTime(o.Drain))},
		{"in the cup", fmt.Sprintf("%.1f g · %.2f%% solids", o.Cup, o.TDS)},
		{"extraction", fmt.Sprintf("%.1f%% · %s", o.Soluble, o.verdict())},
	} {
		if w >= 42 {
			lines = append(lines, c.muted+fit(pair[0], 13)+c.green+pair[1])
		} else {
			lines = append(lines, wrap(pair[0]+"  "+pair[1], w)...)
		}
	}
	lines = append(lines, c.rule+strings.Repeat("─", w))
	if !compact {
		lines = append(lines, code...)
	}
	lines = append(lines, "")
	lines = append(lines, wrap(r.advice(o), w)...)
	lines = append(lines, wrap(c.muted+"paste the code into / here or on the web.", w)...)
	return lines
}

func (b *brewer) controls(c *palette, w, h int) []string {
	r := b.r
	lines := []string{c.accent + fmt.Sprintf("0%d  %s", b.stage+1, titles[b.stage])}
	add := func(style, s string) {
		for _, line := range wrap(s, w) {
			lines = append(lines, style+line)
		}
	}
	var tip string
	roomy := h >= 13
	if roomy {
		lines = append(lines, "")
	}
	switch b.stage {
	case grind:
		if roomy {
			values := []string{fmt.Sprintf("grind    %d / 9", r.grind), fmt.Sprintf("dose     %d g", r.dose), fmt.Sprintf("kettle   %d°c", r.temp), "roast    " + roasts[r.roast-1]}
			for i, value := range values {
				if i == b.dial && b.ground == 0 && !b.auto {
					lines = append(lines, c.pick+" ‹ "+value+" › ")
				} else {
					lines = append(lines, c.muted+"   "+value)
				}
			}
			lines = append(lines, "")
		} else {
			dials := []string{fmt.Sprintf("grind %d/9", r.grind), fmt.Sprintf("%d g dose", r.dose), fmt.Sprintf("%d°c", r.temp), roasts[r.roast-1]}
			add(c.green, "‹ "+dials[b.dial]+" ›")
		}
		add(c.ink, fmt.Sprintf("%.1f / %d g", b.ground, r.dose))
		if h >= 9 {
			lines = append(lines, meter(c, b.ground/float64(r.dose), w))
		}
		switch {
		case b.full():
			add(c.green, "dose ready · ↵ bloom")
		case b.auto:
			add(c.green, "grinding · ↵ stop")
		default:
			add(c.green, "space crank · ↵ finish dose")
		}
		if b.speed > 0 {
			tip = fmt.Sprintf("%.1f turns/s · the burrs coast when you let go.", b.speed*2.6/(2*math.Pi))
		} else if b.ground == 0 {
			tip = "↑↓ setting · ← → adjust. 1 is fine, 9 is coarse."
		}
		if b.last.water > 0 {
			add(c.muted, "b repeat last cup")
		}
	case bloom:
		add(c.ink, fmt.Sprintf("%d g · %d s · aim 30 s", r.bloom, int(b.age)))
		if h >= 9 {
			lines = append(lines, meter(c, float64(r.bloom)/float64(4*r.dose), w))
		}
		add(c.green, fmt.Sprintf("space pour · aim for %d g", 3*r.dose))
		if r.bloom < 2*r.dose {
			add(c.green, fmt.Sprintf("↵ wet to %d g", 3*r.dose))
		} else if b.age < 30 {
			add(c.green, "w wait to 30 s · ↵ pour early")
		} else if b.age == 90 {
			add(c.green, "↵ main pour")
		} else {
			add(c.green, "w +10 s · ↵ main pour")
		}
		tip = "6 g per tap. the 8× clock starts when the water hits. those bubbles are gas leaving the grounds."
	case pour:
		add(c.ink, fmt.Sprintf("%d / %d g · 1 : %.1f", r.water, b.target(), float64(r.water)/float64(r.dose)))
		if h >= 9 {
			lines = append(lines, meter(c, float64(r.water)/float64(b.target()), w))
		}
		flow := fmt.Sprintf("%d g/s", r.rate)
		if r.water == r.bloom {
			flow += " · ← → adjust flow"
		} else {
			flow += fmt.Sprintf(" · %d rest", len(r.rests))
			if len(r.rests) != 1 {
				flow += "s"
			}
		}
		add(c.muted, flow)
		switch {
		case b.auto:
			add(c.green, "↵ pause pour")
		case r.water < 12*r.dose:
			add(c.green, "space pour · ↵ fill to target")
		default:
			if r.water < b.target() {
				add(c.green, "f fill to target")
			}
			if r.water == 20*r.dose {
				add(c.green, "↵ draw down")
			} else {
				add(c.green, "space pour · ↵ draw down")
			}
		}
		if b.canRest() {
			add(c.green, "w rest 12 s")
		}
		tip = "the scale includes the bloom. a tap pours for one brew second."
		if r.water == b.target() {
			tip = "a 1:16. this is where i’d stop."
		}
	case draw:
		left := 1 - b.elapsed/b.result.Drain
		pending := b.result.Pending * left * left
		flow := 2 * b.result.Pending * left / b.result.Drain
		add(c.ink, fmt.Sprintf("%.1f g · %.2f g/s", b.result.Cup-pending, flow))
		if h >= 8 {
			lines = append(lines, meter(c, 1-left*left, w))
		}
		add(c.muted, brewTime(b.result.Elapsed-b.result.Drain+b.elapsed)+" · 14× clock")
		add(c.green, "↵ skip the wait")
		tip = fmt.Sprintf("about %.0f g left to drain. the grounds hold on to %.1f g.", pending, 1.85*float64(r.dose))
	case taste:
		age := brewTime(b.seconds())
		if b.seconds() >= 86400 {
			age = "yesterday or earlier"
		} else if b.seconds() >= 3600 {
			age = fmt.Sprintf("%d h on the desk", int(b.seconds())/3600)
		}
		add(c.ink, fmt.Sprintf("%.1f°c · %s · %s", b.temperature(), warmth(b.temperature()), age))
		if h >= 9 {
			lines = append(lines, meter(c, b.temperature()/100, w))
		}
		add(c.muted, fmt.Sprintf("%.1f g left · %s", b.remaining(), sipCount(len(b.sips))))
		if b.remaining() > 0 {
			action := "space sip"
			if b.temperature() > 23 {
				action += " · w wait 2 min"
			}
			add(c.green, action)
		}
		add(c.green, "↵ receipt · c carry this cup")
		tip = b.note
		if tip == "" {
			tip = "give it a taste. then let it cool and see what changes."
		}
		if b.remaining() == 0 {
			tip = "last drop."
		}
	}
	if tip != "" && (roomy || b.stage == taste) {
		if h > len(lines)+3 {
			lines = append(lines, "")
		}
		add(c.muted, tip)
	}
	return lines
}

func (b *brewer) view(c *palette, w, h int) view {
	if b.stage == receipt {
		hint := "↵ repeat   c carry this cup   t adjust recipe   r reset   esc back"
		if w < 66 {
			hint = "↵ repeat  c carry  t tweak  esc"
		}
		lines := b.ticket(c, w, h)
		if len(lines) > h {
			hint = "↑↓ scroll  ↵ repeat  t adjust recipe  esc"
			if w < 42 {
				hint = "↑↓  ↵ repeat  c carry  esc"
			}
		}
		return view{lines: lines, footer: hint}
	}
	hint := "space act   enter next   r reset   n notes   esc back"
	if w < 53 {
		hint = "r reset  n notes  esc"
	}
	if b.stage == grind && b.ground == 0 && h < 13 {
		hint = "↑↓ pick  ←→ adjust  esc"
	}
	if w < 61 || h < 13 || c.profile > termenv.ANSI256 {
		return view{lines: b.controls(c, w, h), footer: hint}
	}
	const side = 28
	art := b.draw().rows(c)
	text := b.controls(c, w-side-3, h)
	return view{lines: text, footer: hint}.beside(art, side)
}

func (b *brewer) draw() bitmap {
	p := picture(28, 26, ' ')
	r := p.rect
	r(0, 23, 28, 1, 'd')
	r(3, 23, 22, 1, 'i')
	p.sprite(4, 22, "br................bb", "ro................rr")
	if b.stage == grind {
		knob := 13 + int(math.Cos(b.angle)*8)
		p.line(13, 3, knob, 2, 'p')
		r(13, 3, 1, 4, 'z')
		p.sprite(knob-1, 1, "aao", "brb")
		r(8, 6, 12, 1, 'p')
		r(9, 7, 10, 4, 'd')
		for i := 0; i < int(math.Ceil(float64(b.r.dose)-b.ground)); i++ {
			r(10+i%8, 10-i/8, 1, 1, "rob"[i%3])
		}
		r(8, 11, 12, 7, 'o')
		r(9, 11, 1, 7, 'a')
		r(8, 12, 12, 1, 'd')
		r(9+b.r.grind, 12, 1, 1, 'w')
		p.sprite(12, 14, "wwww.", "wwwww", "yyyy.")
		r(9, 18, 10, 5, 'd')
		n := int(math.Ceil(4 * b.ground / float64(b.r.dose)))
		r(9, 23-n, 10, n, 'b')
		r(10, 18, 1, 5, 'p')
		r(8, 22, 12, 1, 'm')
		return p
	}
	r(8, 16, 12, 7, 'o')
	r(9, 16, 1, 6, 'y')
	p.sprite(20, 17, "aa.", "..a", "..a", "aa.")
	r(8, 16, 12, 1, 'w')
	if b.stage == taste {
		p.sprite(11, 18, "#....#", "......", "..rr..")
		if b.temperature() > 45 && b.remaining() > 0 {
			p.sprite(11, 8, "..p..p.", "..p..p.", ".p..p..", "p..p...", "p..p...", ".p..p..")
		}
		return p
	}
	if b.stage != draw {
		p.sprite(13, 0, "......ddd.", "......pppp", "zzz...zpzzb", "...zzzzpzzb", "......zzzz.")
		if b.auto || b.r.bloom > 0 {
			r(13, 3, 1, 4, 'h')
		}
	}
	r(6, 7, 16, 1, 'w')
	r(7, 6, 14, 1, 'r')
	for i := 0; i < 6; i++ {
		r(6+i, 8+i, 16-2*i, 1, "gl"[i%2])
		r(7+i, 8+i, 1, 1, 'w')
	}
	if b.r.bloom > 0 {
		r(13, 14, 1, 1, 'b')
	}
	r(11, 17, 6, 5, 'm')
	fill := 0
	if b.stage == draw {
		fill = 1 + int(4*b.elapsed/b.result.Drain)
	} else if b.stage == pour {
		fill = b.r.water / b.target()
	}
	r(11, 22-fill, 6, fill, '#')
	return p
}
