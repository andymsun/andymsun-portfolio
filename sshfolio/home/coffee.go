package home

import (
	"fmt"
	"math"
	"time"
)

type phase int

const (
	grind phase = iota
	bloom
	pour
	draw
	taste
	receipt
)

var titles = []string{"grind the beans", "let it bloom", "pour slowly", "drawdown", "take a sip", "one pour-over."}

type brewer struct {
	stage                                        phase
	r                                            recipe
	dial                                         int
	ground, speed, angle, age, fraction, elapsed float64
	auto                                         bool
	result                                       extraction
	last                                         recipe
	served                                       time.Time
	wait                                         int
	sips                                         []int64
	note                                         string
}

func newBrewer() *brewer {
	return &brewer{r: recipe{dose: 18, grind: 5, temp: 94, roast: 2, rate: 6}}
}

func (b *brewer) reset() {
	last := b.last
	*b = *newBrewer()
	b.last = last
}

func (b *brewer) full() bool         { return b.ground >= float64(b.r.dose) }
func (b *brewer) target() int        { return 16 * b.r.dose }
func (b *brewer) remaining() float64 { return max(0, b.result.Cup-12*float64(len(b.sips))) }
func (b *brewer) seconds() float64   { return float64(b.wait) + max(0, time.Since(b.served).Seconds()) }

func (b *brewer) temperature() float64 {
	if b.served.IsZero() {
		return 0
	}
	return b.temperatureAt(b.seconds())
}

func (b *brewer) temperatureAt(seconds float64) float64 {
	return 22 + (b.result.Temperature-22)*math.Exp(-seconds/(610*math.Pow(b.result.Cup/250, .65)))
}

func warmth(t float64) string {
	switch {
	case t >= 65:
		return "hot"
	case t >= 50:
		return "warm"
	case t >= 35:
		return "cool"
	default:
		return "cold"
	}
}

func (b *brewer) tasteNote(at float64) string {
	verdict := b.result.verdict()
	notes := map[string]string{
		"sharp": "lemon pith. i’d like a little more sweetness.",
		"dry":   "strong black tea. that dry finish hangs around.",
		"thin":  "a little hollow. i keep looking for the finish.",
		"heavy": "almost syrupy. i’d add a splash of water.",
		"sweet": []string{"peach and honey.", "orange and brown sugar.", "cocoa and toasted nuts."}[b.r.roast-1],
	}
	switch warmth(at) {
	case "hot":
		return "mostly heat right now. try it two minutes later."
	case "cool":
		if verdict == "sweet" {
			return "less aroma, more fruit. this is my favorite sip."
		}
		return "the edges stand out now. " + notes[verdict]
	case "cold":
		if verdict == "sweet" {
			return "still sweet, even cold. i’ll take that."
		}
		return "cold now. " + notes[verdict]
	default:
		return notes[verdict]
	}
}

func (b *brewer) running() bool {
	switch b.stage {
	case grind:
		return b.speed > 0 || b.auto
	case bloom:
		return b.r.bloom > 0 && b.age < 90
	case pour:
		return b.auto
	case draw:
		return true
	case taste:
		return b.temperature() > 22.1
	default:
		return false
	}
}

func (b *brewer) advance(dt float64) {
	switch b.stage {
	case grind:
		const drag = 4.2
		if b.auto {
			b.speed = max(5.5, b.speed)
		}
		active := min(dt, b.speed/drag)
		turns := active * (b.speed - drag*active/2)
		b.angle += 2.6 * turns
		b.ground = min(float64(b.r.dose), b.ground+turns*(.8+.04*float64(b.r.grind)))
		b.speed = max(0, b.speed-drag*dt)
		if b.full() {
			b.speed = 0
			b.auto = false
		}
	case bloom:
		if b.r.bloom > 0 {
			b.age = min(90, b.age+8*dt)
		}
	case pour:
		if b.auto {
			b.fraction += dt * 8 * float64(b.r.rate)
			g := int(b.fraction)
			b.fraction -= float64(g)
			b.r.water = min(b.target(), b.r.water+g)
			if b.r.water == b.target() {
				b.auto = false
			}
		}
	case draw:
		b.elapsed = min(b.result.Drain, b.elapsed+14*dt)
		if b.elapsed >= b.result.Drain {
			b.serve()
		}
	}
}

func (b *brewer) serve() {
	b.stage = taste
	b.last = b.r
	b.served = time.Now()
}

func (b *brewer) repeat(r recipe) {
	b.reset()
	b.r = r
	b.result = r.extract()
	b.serve()
}

func (b *brewer) adjust(delta int) {
	r := &b.r
	if b.stage == pour && r.water == r.bloom && !b.auto {
		r.rate = min(9, max(3, r.rate+delta))
	}
	if b.stage != grind || b.ground > 0 || b.speed > 0 || b.auto {
		return
	}
	switch b.dial {
	case 0:
		r.grind = min(9, max(1, r.grind+delta))
	case 1:
		r.dose = min(24, max(12, r.dose+delta))
	case 2:
		r.temp = min(99, max(85, r.temp+delta))
	case 3:
		r.roast = min(3, max(1, r.roast+delta))
	}
}

func (b *brewer) act() {
	r := &b.r
	if b.auto {
		b.auto = false
		return
	}
	switch b.stage {
	case grind:
		if !b.full() {
			b.speed = min(8, b.speed+3.65)
		}
	case bloom:
		stop := 3 * r.dose
		if r.bloom >= stop {
			stop = 4 * r.dose
		}
		r.bloom = min(stop, r.bloom+6)
		b.age = max(b.age, float64(r.bloom)/6)
	case pour:
		stop := b.target()
		if r.water >= stop {
			stop = 20 * r.dose
		}
		r.water = min(stop, r.water+r.rate)
	case taste:
		if b.remaining() > 0 {
			b.sips = append(b.sips, int64(b.seconds()))
			b.describeSip()
		}
	}
}

func (b *brewer) describeSip() {
	if n := len(b.sips); n > 0 {
		t := b.temperatureAt(float64(b.sips[n-1]))
		b.note = fmt.Sprintf("last sip, %.0f°c · %s", t, b.tasteNote(t))
	}
}

func (b *brewer) canRest() bool {
	rests := b.r.rests
	return b.r.water > b.r.bloom && len(rests) < 4 && (len(rests) == 0 || rests[len(rests)-1] < b.r.water)
}

func (b *brewer) rest() {
	switch b.stage {
	case bloom:
		if b.r.bloom == 0 {
			return
		}
		if b.age < 30 {
			b.age = 30
		} else {
			b.age = min(90, b.age+10)
		}
	case pour:
		if b.canRest() {
			b.auto = false
			b.r.rests = append(b.r.rests, b.r.water)
		}
	case taste:
		if b.remaining() > 0 && b.temperature() > 23 {
			b.wait += 120
		}
	}
}

func (b *brewer) next() {
	r := &b.r
	switch b.stage {
	case grind:
		if b.full() {
			b.stage = bloom
		} else {
			b.auto = !b.auto
		}
	case bloom:
		if r.bloom < 2*r.dose {
			r.bloom = 3 * r.dose
			b.age = max(b.age, float64(r.bloom)/6)
		} else {
			r.seconds = max((r.bloom+5)/6, int(math.Round(b.age)))
			r.water = r.bloom
			b.stage = pour
		}
	case pour:
		if b.auto || r.water < 12*r.dose {
			b.auto = !b.auto
		} else {
			b.result = r.extract()
			b.stage = draw
		}
	case draw:
		b.serve()
	case taste:
		b.stage = receipt
	case receipt:
		b.repeat(b.r)
	}
}

func (b *brewer) key(k string) bool {
	switch k {
	case "left", "h":
		b.adjust(-1)
	case "right", "l":
		b.adjust(1)
	case "up", "down", "k", "j":
		if b.stage != grind || b.ground > 0 {
			return false
		}
		delta := 1
		if k == "up" || k == "k" {
			delta = -1
		}
		b.dial = (b.dial + delta + 4) % 4
	case " ":
		b.act()
	case "enter":
		b.next()
	case "w":
		b.rest()
	case "f":
		if b.stage == pour && b.r.water < b.target() {
			b.auto = true
		}
	case "t":
		if b.stage != receipt {
			return false
		}
		r := b.r
		b.reset()
		b.r.grind, b.r.temp, b.r.roast, b.r.dose, b.r.rate = r.grind, r.temp, r.roast, r.dose, r.rate
	case "b":
		if b.last.water == 0 {
			return false
		}
		b.repeat(b.last)
	case "r":
		b.reset()
	default:
		return false
	}
	return true
}
