package home

import (
	"image"
	"image/color"
	"strconv"
)

// DeskImage is the 56-column, 21-row terminal still used on the web.
func DeskImage() image.Image {
	p := drawDesk(56, 42)
	img := image.NewRGBA(image.Rect(0, 0, len(p[0]), len(p)))
	p.paint(img, 0, 0)
	return img
}

func (p bitmap) paint(img *image.RGBA, ox, oy int) {
	for y, row := range p {
		for x, cell := range row {
			if cell == ' ' {
				continue
			}
			value, err := strconv.ParseUint(paints[cell].rgb[1:], 16, 24)
			if err != nil {
				panic(err)
			}
			img.SetRGBA(x+ox, y+oy, color.RGBA{uint8(value >> 16), uint8(value >> 8), uint8(value), 255})
		}
	}
}

// Snap the window, skyline and desk to the available cells. Small objects
// keep their own pixel grids, even at 80 columns.
func drawDesk(w, h int) bitmap {
	p := picture(w, h, 'd')
	r := p.rect
	x0, x1 := w/6, w-w/6
	sill, table := h*62/100, h*69/100
	r(x0-1, 0, x1-x0+2, sill+1, '#')
	r(x0, 0, x1-x0, sill, 'n')
	for y := 3; y < sill; y++ {
		r(x0+1, y, x1-x0-2, 1, "nusvc"[min(4, (y-3)*6/sill)])
		if y < sill/2 {
			for x := x0 + 1 + (y*3)%7; x < x1-1; x += 9 {
				r(x, y, 1, 1, "pzs"[(x*y)%3])
			}
		}
	}
	p.sprite(w*66/100-2, h/8, "...w.", ".u..w", ".uu.w", "..www", ".www.")
	for x := x0 + 1; x < x1-2; x += 3 {
		y := sill/2 + (x*13+17)%max(2, h/5)
		r(x, y, 3, sill-y, 't')
		r(x+1, y+1, 1, 1, 'b')
	}
	for _, x := range []int{w * 35 / 100, w * 62 / 100, w * 74 / 100} {
		y := sill*3/5 + (x*31)%max(2, h/7)
		r(x, y, 3, sill-y, 'x')
		for j := y + 1; j < sill; j += 2 {
			r(x+1, j, 1, 1, 'o')
		}
	}
	tower, roof := w*44/100, h*22/100
	r(tower-1, roof+3, 6, sill-roof-3, 'x')
	r(tower, roof, 4, sill-roof, 'x')
	for _, x := range []int{tower, tower + 3} {
		r(x, roof-3, 1, 3, '#')
		r(x, roof-3, 1, 1, 'c')
	}
	for y := roof + 1; y < sill-2; y += 2 {
		r(tower+(y%3)/2, y, 1, 1, 'y')
		r(tower+2, y, 1, 1, 'b')
	}
	r(x0, 0, x1-x0, 1, 'r')
	r(x0, 2, x1-x0, 1, 'm')
	r(x0, 3, x1-x0, 1, '#')
	r(x0, sill-4, x1-x0, 4, '#')
	for x := x0 + 1; x < x1-2; x++ {
		r(x, sill-4, 1, 3, 'p')
		r(x, sill-2, 1, 1, 'b')
		r(x, sill-3, 1, 1, "xyyy"[x%4])
	}
	for _, x := range []int{x0, w * 31 / 100, w * 56 / 100, x1 - 1} {
		r(x, 3, 1, sill-3, '#')
	}
	r(x0-1, sill, x1-x0+2, 1, 'b')
	// Shelves and little prints pinned to either side of the window.
	for _, x := range []int{0, x1 + 1} {
		for i := 0; i < x0-1; i++ {
			y := (i*2 + 1) % 3
			r(x+i, y, 1, h/7+1-y, "blrymb"[i%6])
		}
		r(x, h/7, x0-1, 1, 'o')
		r(x, h/7+1, x0-1, 1, '#')
	}
	p.sprite(x1+2, h/7+3, "pppp", "pysp", "pttp", "pppp")
	r(0, table, w, h-table, 'r')
	r(0, table, w, 1, 'o')
	r(0, h-3, w, 3, 'i')
	r(0, h-3, w, 1, 'm')
	for i := 0; i < w/2; i++ {
		r(i*7%w, table+2+i*13%(h-table-5), 2, 1, "bm"[i%2])
	}
	// Lamp, cone of light, three books.
	lx, ly := w/5, h*38/100
	for y := ly + 3; y < table+1; y++ {
		k := (y - ly) / 3
		r(lx-2-k, y, 2*k+4, 1, 'b')
		r(lx-k, y, max(1, k*2), 1, 'o')
	}
	p.line(2, table, 1, ly+3, '#')
	p.line(1, ly+3, lx-2, ly-2, 'o')
	p.line(2, ly+4, lx-1, ly-2, '#')
	p.line(lx-1, ly-2, lx+1, ly, '#')
	p.sprite(lx-3, ly, "..ooo..", ".oaaob.", "oyyyyyo", "..ww...")
	r(0, table, x0, 1, '#')
	for i := 0; i < 3; i++ {
		y := table + 2*i
		r(0, y, x0+i%2, 2, '#')
		r(1, y, x0-1+i%2, 1, "bly"[i])
		r(2, y, x0-3, 1, 'p')
	}
	// Plant and pot.
	px := w - w/12 - 1
	for i := -4; i <= 4; i++ {
		y := table - 7 - (13+i*17+100)%max(3, h/5)
		p.line(px, table-3, px+i, y, "llgfl"[(i+4)%5])
		r(px+i-1, y, 2, 2, "lgglf"[(i+4)%5])
	}
	p.sprite(px-2, table-4, "aaaaa", ".obr.", ".obr.", ".brr.")
	// Laptop and Tonic.
	x, y := w*28/100, table-h*22/100
	sw := w * 36 / 100
	r(x, y, sw, table-y+3, '#')
	r(x, y, sw, 1, 'p')
	p.sprite(x+1, y+1, "ayg")
	p.sprite(x+sw/2-3, y+(table-y-3)/2, ".p.p..", "wwwwy.", "w#w#wy", "wwwww.", "aaaa..")
	p.sprite(x+sw/2-2, table, "ooygh")
	r(x-1, table+3, sw+2, 1, 'p')
	for j := 0; j < sw; j += 2 {
		r(x+j, table+3, 1, 1, 'd')
	}
	r(x-2, table+4, sw+4, 1, 'b')
	r(x-2, table+5, sw+4, 1, 'd')
	r(x+sw/2-2, table+4, 5, 1, 'p')
	p.sprite(x+sw+2, table-4, ".p.p..", "p...p.", ".p.p..", "......", "yrrry.", "wwwwya", "w#w#ya", "wwwwy.", ".yyy..")
	p.sprite(w-6, h-8, ".tt...", "zzzzzz", "d##h#d", "d#zu#d", "dddddd")
	p.sprite(w/9, h-6, "..yyyyyy..#", ".ybbbyyy#.", "yyyyyyyo..")
	return p
}
