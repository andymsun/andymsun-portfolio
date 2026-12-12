package home

import (
	"image"
	"math"
)

// One 48 × 40 drawing fits beside a page on a wide terminal. The browser
// uses the same nine drawings as a 3 × 3 sprite sheet.
var objects = []string{"when2eat", "samoa", "train", "courts", "lawvics", "shelf", "about", "why", "contact"}

func ObjectsImage() image.Image {
	sheet := image.NewRGBA(image.Rect(0, 0, 144, 120))
	for i, id := range objects {
		still(id).paint(sheet, i%3*48, i/3*40)
	}
	return sheet
}

func (p bitmap) oval(x, y, rx, ry int, ink byte) {
	for j := -ry; j <= ry; j++ {
		k := int(math.Round(float64(rx) * math.Sqrt(1-float64(j*j)/float64(ry*ry))))
		p.rect(x-k, y+j, 2*k+1, 1, ink)
	}
}

func still(id string) bitmap {
	p := picture(48, 40, ' ')
	r := p.rect
	p.oval(24, 34, 20, 2, 'i')
	r(9, 34, 29, 1, '#')
	switch id {
	case "when2eat":
		// A noodle carton, still hot.
		for _, x := range []int{14, 20} {
			p.sprite(x, 3, "..p", "..p", ".p.", "p..", "p..", ".p.")
		}
		p.line(25, 19, 37, 3, 'a')
		p.line(26, 19, 38, 3, 'y')
		p.line(28, 19, 43, 6, 'a')
		p.line(29, 19, 44, 6, 'y')
		r(12, 11, 15, 7, 'p')
		r(13, 10, 13, 2, 'w')
		p.line(12, 12, 5, 18, 'p')
		p.line(5, 18, 13, 23, 'p')
		p.line(31, 12, 40, 18, 'w')
		p.line(40, 18, 33, 22, 'p')
		for i := 0; i < 5; i++ {
			p.oval(20+i, 16+i, 12, 2, "rcoyb"[i])
		}
		p.sprite(12, 13, "...l..yy....oo", "..g..yaay..yy..gg", ".yy.oyalyaay.l..ooyy", "y..ygoy.y..ay..gb.y.", "oya.yo.yyoyo.yy.ya..")
		for i := 0; i < 16; i++ {
			k := i / 5
			r(9+k, 18+i, 28-k*2, 1, 'p')
			r(10+k, 18+i, 20-k*2, 1, 'w')
			r(29-k, 18+i, 1, 1, 'e')
		}
		r(9, 18, 28, 2, 'e')
		r(15, 33, 17, 1, 'b')
		r(14, 32, 14, 1, 'o')
		p.oval(20, 26, 5, 4, 'B')
		p.sprite(17, 24, "wwwww.w", "wBBBw.w", "wwwwwww", ".wwwww.", "..www..")
		p.line(11, 20, 15, 24, 'p')
		p.line(15, 24, 26, 17, 'p')
		r(6, 35, 3, 1, 'g')
		p.sprite(36, 30, ".gy", "glg", ".l.")
	case "samoa", "research":
		// The two edits meet on a shared page.
		for i := 0; i < 21; i++ {
			r(4+i/5, 7+i, 24, 1, 'b')
			r(5+i/5, 6+i, 23, 1, 'y')
			r(21-i/5, 8+i, 22, 1, 'l')
			r(21-i/5, 7+i, 21, 1, 'g')
		}
		r(10, 5, 13, 3, 'o')
		r(27, 3, 9, 5, 'l')
		r(27, 3, 9, 1, 'g')
		r(12, 10, 23, 25, 'r')
		r(11, 9, 23, 25, 'e')
		r(11, 9, 22, 23, 'w')
		r(14, 8, 5, 3, 'z')
		r(15, 6, 3, 5, 'i')
		r(16, 7, 1, 5, 'h')
		r(14, 13, 11, 2, 'r')
		for i, n := range []int{16, 12, 17, 10, 15, 12} {
			r(14, 17+i*2, n, 1, 'p')
		}
		r(15, 18, 10, 3, 'a')
		r(16, 19, 8, 1, 'r')
		r(19, 24, 11, 3, 'g')
		r(20, 25, 9, 1, 'l')
		r(33, 17, 5, 3, 'o')
		r(33, 23, 4, 3, 'g')
		for j := 0; j < 4; j++ {
			p.line(28+j, 32, 40+j, 20, "maby"[j])
		}
		p.sprite(27, 31, ".yyp", ".wp.", "r...", "#...")
	case "train":
		// The Loop car in the strip of light reflected on the platform.
		for i := 0; i < 15; i++ {
			r(6+i*13%34, 31+i%6, 2+i%6, 1, "btaos"[i%5])
		}
		for i := 0; i < 35; i++ {
			x, y := 3+i, 14-i/6
			r(x, y, 1, 14+i/6, 'z')
			r(x, y+1, 1, 2, 'p')
			r(x, y+4, 1, 6, 'x')
			if i%5 > 0 {
				r(x, y+5, 1, 4, 'y')
			}
			if i%5 == 2 {
				r(x, y+7, 1, 2, 'r')
			}
			r(x, y+11, 1, 1, 'o')
		}
		r(25, 9, 17, 21, 'i')
		r(27, 7, 13, 22, 'p')
		r(26, 8, 15, 19, 'h')
		r(26, 10, 15, 9, 'n')
		r(28, 11, 4, 7, 'u')
		r(35, 11, 4, 7, 'u')
		r(30, 11, 2, 3, 'z')
		r(37, 11, 2, 3, 'z')
		r(26, 21, 15, 2, 'o')
		r(29, 8, 9, 2, '#')
		r(31, 8, 6, 1, 'y')
		p.oval(28, 23, 1, 1, 'w')
		p.oval(39, 23, 1, 1, 'w')
		r(31, 20, 5, 8, 'z')
		r(32, 21, 3, 4, 'n')
		r(26, 27, 15, 1, 'i')
		r(27, 28, 3, 3, '#')
		r(36, 28, 3, 3, '#')
		r(3, 28, 42, 1, 't')
		r(2, 30, 44, 1, 'b')
		p.sprite(7, 4, "iiiii", "..i..", "..i..", "yyyyy", ".www.")
		r(5, 3, 2, 29, 'i')
		r(5, 3, 9, 1, 'i')
	case "courts":
		p.line(11, 31, 27, 16, 'z')
		p.line(11, 32, 28, 16, 'p')
		for i := 0; i < 4; i++ {
			p.line(6+i, 33, 14+i, 25, "rayo"[i])
		}
		p.oval(29, 14, 11, 11, 'g')
		p.oval(29, 14, 10, 10, 'l')
		p.oval(29, 14, 9, 9, 'f')
		for i := -7; i <= 7; i += 2 {
			j := int(math.Sqrt(float64(75 - i*i)))
			r(29+i, 14-j, 1, 2*j+1, 'l')
			r(29-j, 14+i, 2*j+1, 1, 'l')
		}
		p.sprite(20, 6, "...yy", "..y..", ".y...", "y....", "y....")
		p.sprite(27, 26, "w..w...w..w", "yw.w..ww.wy", "yw.w..w.wwy", ".w.ww.w.wy.", ".ywww.wwwy.", "..yw.w.ww..", "..wwwwwww..", "...lllll...", "...wwwww...", "....yey....")
	case "lawvics":
		// A folded map. Leave the unresolved square under the glass.
		for x := 0; x < 36; x++ {
			k := x / 12
			y := 8 + (x%12)/3
			if k == 1 {
				y = 11 - (x%12)/3
			}
			r(x+5, y, 1, 22, "pep"[k])
			r(x+5, y+1, 1, 20, "lgg"[k])
			r(x+5, y+1+x*5%11, 1, 4, "gll"[k])
		}
		p.line(6, 26, 17, 17, 'w')
		p.line(17, 17, 28, 23, 'p')
		p.line(9, 15, 23, 28, 'y')
		p.line(36, 10, 13, 32, 'h')
		for j := 0; j < 5; j++ {
			p.line(30+j, 24, 39+j, 33, "irboy"[j])
		}
		p.oval(26, 18, 10, 10, '#')
		p.oval(26, 18, 9, 9, 'o')
		p.oval(26, 18, 8, 8, 'w')
		p.oval(26, 18, 7, 7, 'f')
		r(22, 14, 9, 8, 'g')
		r(23, 15, 7, 6, 'l')
		p.sprite(25, 15, "aaa", "aaa", ".a.", ".a.", "...", ".y.")
		p.sprite(20, 11, "...ww", "..w..", ".w...", "w....")
	case "shelf":
		r(8, 16, 32, 16, 'r')
		for i := 0; i < 3; i++ {
			x, y := 9+i*6, 5+i*3
			r(x, y, 18, 17, '#')
			r(x, y, 17, 17, "lbn"[i])
			r(x+3, y, 10, 6, 'p')
			r(x+9, y+1, 2, 4, 'i')
			r(x+2, y+8, 13, 9, 'e')
			r(x+2, y+8, 13, 2, "gau"[i])
			r(x+4, y+11, 8, 1, 'r')
		}
		r(7, 23, 34, 12, 'r')
		r(8, 23, 29, 11, 'o')
		r(6, 22, 36, 2, 'a')
		r(7, 22, 28, 1, 'y')
		r(9, 25, 1, 9, 'a')
		r(16, 26, 12, 6, 'm')
		r(17, 26, 11, 5, 'w')
		p.sprite(19, 27, "x......", "..x.xxx", "x......")
	case "about":
		r(23, 3, 18, 21, 'p')
		r(22, 3, 18, 20, 'w')
		r(24, 5, 14, 13, 'u')
		r(24, 10, 14, 9, 'v')
		r(24, 13, 14, 6, 'a')
		p.oval(33, 10, 2, 2, 'y')
		r(26, 12, 3, 6, 't')
		r(31, 15, 4, 3, 'n')
		p.line(6, 25, 3, 31, 'o')
		p.line(3, 31, 6, 35, 'a')
		p.line(6, 35, 18, 34, 'o')
		r(7, 14, 30, 20, 'i')
		r(10, 12, 5, 4, 'z')
		r(17, 11, 12, 6, 'd')
		r(7, 15, 30, 5, 'z')
		r(7, 15, 30, 1, 'p')
		r(7, 20, 31, 12, 't')
		r(9, 17, 5, 3, 'i')
		r(10, 17, 3, 2, 'w')
		r(31, 18, 6, 14, 'x')
		r(33, 16, 3, 2, 'o')
		r(34, 20, 1, 10, 't')
		p.oval(21, 25, 10, 10, '#')
		p.oval(21, 25, 9, 9, 'z')
		p.oval(21, 25, 8, 8, 'x')
		p.oval(21, 25, 6, 6, '#')
		p.oval(21, 25, 4, 4, 'u')
		p.oval(20, 24, 3, 3, 'n')
		p.oval(19, 22, 1, 1, 'h')
		r(18, 21, 1, 1, 'w')
		r(22, 28, 2, 1, 's')
		p.sprite(38, 28, ".bbbbb.", "oyyyyyb", "oabbbab", "obbbbbb", ".bbbbb.")
	case "why":
		r(28, 5, 14, 26, 'd')
		for i := 0; i < 3; i++ {
			y := 6 + 8*i
			r(29, y, 12, 7, 'z')
			r(29, y, 12, 1, 'p')
			r(30, y+2, 8, 4, 'i')
			r(31, y+3, 6, 1, 't')
			r(39, y+4, 1, 1, "ggy"[i])
		}
		r(5, 14, 22, 17, 'i')
		r(6, 14, 20, 1, 'p')
		r(7, 16, 18, 12, 'n')
		p.sprite(11, 19, "g........", ".g.......", "..g......", ".g.......", "g...wwww.")
		r(4, 30, 24, 3, 'p')
		r(2, 32, 28, 2, 'z')
		r(13, 32, 6, 1, 'w')
		r(27, 29, 7, 2, 'o')
		r(32, 29, 2, 7, 'a')
		r(33, 35, 10, 2, 'o')
		r(42, 23, 2, 13, 'a')
		r(39, 22, 5, 2, 'y')
	case "contact":
		p.oval(23, 17, 11, 8, 'i')
		for i := 0; i < 11; i++ {
			r(22-i*2, 6+i, 4*i+1, 1, 'b')
		}
		r(8, 16, 33, 18, 'r')
		r(11, 9, 26, 21, 'w')
		r(13, 11, 7, 2, 'o')
		r(13, 15, 18, 1, 'p')
		r(13, 17, 15, 1, 'p')
		r(13, 19, 11, 1, 'p')
		p.sprite(29, 11, ".bb.bb.", "baayaab", "baaaaab", ".baaab.", "..bab..", "...b...")
		for i := 0; i < 17; i++ {
			j := min(16, 2*i)
			r(7, 16+i, j, 1, 'e')
			r(39-j, 16+i, j+1, 1, 'y')
		}
		for i := 0; i < 11; i++ {
			r(22-i, 23+i, 3+2*i, 1, 'e')
		}
		p.line(6, 33, 22, 23, 'w')
		p.line(22, 23, 40, 33, 'p')
		r(7, 33, 33, 1, 'y')
	}
	return p
}
