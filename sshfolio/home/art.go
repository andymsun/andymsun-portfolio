package home

import (
	"strings"

	"github.com/muesli/termenv"
)

// The dark end of the xterm color cube has large gaps. Choose the closest
// usable swatches by hand so adjacent objects stay distinct on 256 colors.
var paints = map[byte]struct {
	rgb   string
	xterm int
}{
	'e': {"#e8ad76", 216}, 'B': {"#c44c36", 166},
	' ': {"#1c191a", 234}, '#': {"#191722", 233}, 'i': {"#251d2b", 235},
	'd': {"#392433", 236}, 'm': {"#583037", 52}, 'r': {"#7e4038", 95},
	'b': {"#a9563d", 131}, 'o': {"#df713e", 173}, 'a': {"#ff9957", 209},
	'y': {"#ffca79", 222}, 'w': {"#ffedbd", 230}, 'p': {"#c3b3a1", 181},
	'f': {"#364340", 237}, 'l': {"#55725a", 65}, 'g': {"#a5c08c", 150},
	'n': {"#28243e", 235}, 'u': {"#3a3257", 60}, 's': {"#5a4162", 96},
	'v': {"#864961", 132}, 'c': {"#c86b61", 167}, 'x': {"#282338", 235},
	't': {"#40324d", 237}, 'z': {"#67607a", 244}, 'h': {"#9caecd", 110},
}

type bitmap [][]byte

func picture(w, h int, bg byte) bitmap {
	p := make(bitmap, h)
	for j := range p {
		p[j] = make([]byte, w)
	}
	p.rect(0, 0, w, h, bg)
	return p
}

func (p bitmap) rect(x, y, w, h int, col byte) {
	for j := max(0, y); j < min(len(p), y+h); j++ {
		for i := max(0, x); i < min(len(p[j]), x+w); i++ {
			p[j][i] = col
		}
	}
}

func (p bitmap) sprite(x, y int, art ...string) {
	for j, row := range art {
		for i := range row {
			if row[i] != '.' {
				p.rect(x+i, y+j, 1, 1, row[i])
			}
		}
	}
}

func (p bitmap) line(x, y, u, v int, col byte) {
	n := max(1, x-u, u-x, y-v, v-y)
	for k := 0; k <= n; k++ {
		p.rect(x+(u-x)*k/n, y+(v-y)*k/n, 1, 1, col)
	}
}

type palette struct {
	profile                                      termenv.Profile
	ink, muted, accent, green, rule, pick, reset string
	fg, bg                                       [256]string
}

func newPalette(profile termenv.Profile) *palette {
	c := &palette{profile: profile}
	if profile == termenv.Ascii {
		return c
	}
	for id, swatch := range paints {
		var col termenv.Color = termenv.RGBColor(swatch.rgb)
		if profile != termenv.TrueColor {
			col = profile.Convert(termenv.ANSI256Color(swatch.xterm))
		}
		c.fg[id], c.bg[id] = col.Sequence(false), col.Sequence(true)
	}
	style := func(fg, bg byte) string { return "\033[0;" + c.fg[fg] + ";" + c.bg[bg] + "m" }
	c.ink, c.muted, c.accent = style('w', ' '), style('p', ' '), style('a', ' ')
	c.green, c.rule, c.pick = style('g', ' '), style('d', ' '), style(' ', 'a')
	c.reset = "\033[0m"
	return c
}

// A cell spans two square pixels. Only change the ink or paper when needed.
func (p bitmap) rows(c *palette) []string {
	rows := make([]string, len(p)/2)
	for y := range rows {
		var row strings.Builder
		var fore, back string
		for x, upper := range p[2*y] {
			lower := p[2*y+1][x]
			if bg := c.bg[lower]; bg != back {
				row.WriteString("\033[" + bg + "m")
				back = bg
			}
			if upper == lower {
				row.WriteByte(' ')
				continue
			}
			if fg := c.fg[upper]; fg != fore {
				row.WriteString("\033[" + fg + "m")
				fore = fg
			}
			row.WriteRune('▀')
		}
		rows[y] = row.String() + c.ink
	}
	return rows
}
