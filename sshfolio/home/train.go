package home

import (
	"fmt"
	"math"
	"strings"

	"github.com/muesli/termenv"
)

const cue = 7.55

type train struct {
	t       float64
	cut     string
	playing bool
	divider int
}

func (v *train) running() bool           { return v.playing }
func (v *train) advance(seconds float64) { v.t = math.Mod(v.t+seconds, 15) }

func (v *train) key(k string) bool {
	switch k {
	case "left", "h":
		v.playing = false
		v.t = max(0, v.t-.25)
	case "right", "l":
		v.playing = false
		v.t = min(15, v.t+.25)
	case " ":
		v.playing = !v.playing
	case "enter":
		if v.cut == "b" {
			v.cut = "a"
		} else {
			v.cut = "b"
		}
	case "a", "b":
		v.cut = k
	case "s":
		if v.cut == "split" {
			v.cut = "a"
		} else {
			v.cut = "split"
		}
	case "[":
		v.divider = max(10, v.divider-5)
		v.cut = "split"
	case "]":
		v.divider = min(90, v.divider+5)
		v.cut = "split"
	case "r":
		v.t = cue
		v.playing = false
	default:
		return false
	}
	return true
}

func (v *train) nose(w int, glare bool) int {
	speed := 133.0
	if glare {
		speed = 157
	}
	return int(math.Round((-92 + (v.t-5.25)*speed) * float64(w) / 336))
}

func (v *train) paint(w, h int, glare bool) bitmap {
	p := picture(w, h, 'n')
	r := p.rect
	rail := h * 2 / 3
	for x := 0; x < w; x += 4 {
		y := 2 + (x*17+7)%max(2, rail/2)
		r(x, y, 3, rail-y, '#')
		r(x+1, y-1, 1, 1, '#')
		r(x+2, (x*7)%max(2, y), 1, 1, 'z')
		for j := y + 1; j < rail; j += 2 {
			r(x+1, j, 1, 1, 'b')
		}
	}
	r(0, rail, w, h-rail, 't')
	r(0, rail, w, 1, 'y')
	for i := 0; i < w; i++ {
		r((i*17+i/3)%w, rail+1+(i*11+i/5)%(h-rail-1), 1+i%3, 1, "xtzu"[i%4])
	}
	nose := v.nose(w, glare)
	car := w * 92 / 336
	for i := 0; i < 5; i++ {
		x := nose - (i+1)*car
		y := rail - max(6, h*2/5)
		r(x+1, y, car-1, rail-y-1, 'z')
		r(x+1, y, car-1, 1, 'p')
		r(x+1, y+1, car-1, 1, '#')
		r(x+1, rail-3, car-1, 1, 'o')
		for j := 2; j < car-1; j += 3 {
			r(x+j, y+1, 2, rail-y-4, 'y')
			if (i+j/3)%4 != 1 {
				r(x+j, y+2, 1, rail-y-5, '#')
			}
			if j == 5 || j == car-5 {
				r(x+j-1, y+1, 1, rail-y-2, 't')
			}
			r(x+j, rail-1, 2, 1, '#')
			if glare {
				r(x+j, rail+2+(j+i)%2, 3, 1, 'a')
				r(x+j-1, h-1-(j+i)%3, 2, 1, 'y')
			} else if (j+i)%2 == 0 {
				r(x+j, h-2-(i+j/3)%2, 1, 1, 'b')
			}
		}
	}
	r(nose-1, rail-3, 1, 1, 'w')
	// Reflected lamp stays fixed as the cars pass behind it.
	r(4, 1, 1, rail+2, '#')
	r(4, 1, 7, 1, '#')
	r(9, 2, 3, 1, 'y')
	r(10, 3, 1, 1, 'w')
	for j := rail + 1; j < h; j++ {
		r(9+j%3, j, 2, 1, "ob"[j%2])
	}
	r(w-6, 0, 1, rail+2, '#')
	p.sprite(w-9, 1, "ppppppp", "xxyxxxy", "ooooooo")
	return p
}

func (v *train) view(c *palette, w, h int) view {
	var lines []string
	if h >= 12 {
		lines = append(lines, c.accent+"last local"+c.muted+"   pixel study · qwen studio")
		if w >= 42 && h >= 16 {
			lines = append(lines, wrap(pages["train"].Body[0], w)...)
		}
		lines = append(lines, "")
	}
	label := map[string]string{"a": "a · quiet", "b": "b · glare", "split": "a | b"}[v.cut]
	mode := "paused"
	if v.playing {
		mode = "playing"
	}
	lines = append(lines, c.green+fmt.Sprintf("%s  %05.2fs  %s", label, v.t, mode))
	rows := min(11, h-len(lines)-2, w/5)
	if rows >= 5 && c.profile <= termenv.ANSI256 {
		p := v.paint(w, rows*2, v.cut == "b")
		if v.cut == "split" {
			b := v.paint(w, rows*2, true)
			divider := v.divider * w / 100
			for y := range p {
				copy(p[y][divider:], b[y][divider:])
				p[y][divider] = 'w'
			}
		}
		lines = append(lines, p.rows(c)...)
	} else if len(lines) < h-2 {
		for _, cut := range []string{"a", "b"} {
			pos := v.nose(max(1, w-3), cut == "b")
			track := strings.Repeat("·", max(1, w-3))
			train := " ▤▤▤›"
			if cut == "b" {
				train = " ▤▤▤»"
			}
			line := []rune(track)
			for i, ch := range []rune(train) {
				if x := pos - 4 + i; x >= 0 && x < len(line) {
					line[x] = ch
				}
			}
			lines = append(lines, c.muted+cut+" "+string(line))
		}
	}
	if h > len(lines) && w > 12 {
		pos := int(v.t * float64(w-1) / 15)
		lines = append(lines, c.rule+strings.Repeat("─", pos)+c.accent+"▌"+c.rule+strings.Repeat("─", w-pos-1))
	}
	if h > len(lines) && w >= 45 {
		lines = append(lines, c.muted+"a quiet   b glare   s split   [ ] divider")
	}
	hint := "← → scrub   space play/pause   ↵ switch   r cue   n notes   esc back"
	if w < 68 {
		hint = "←→ seek  space play  ↵ switch  s split  esc"
	}
	if w < 44 {
		hint = "←→  space  a/b  s  esc"
	}
	return view{lines: lines, footer: hint}
}
