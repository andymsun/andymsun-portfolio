package home

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var cupPrefix = regexp.MustCompile(`(?i)^(?:/?cup\s+)?c[0-9]+\.`)

type pocket struct {
	recipe recipe
	start  int64
	slot   int
	sips   []int64
}

// A checksum catches typing mistakes on the way between terminals.
func checkTag(s string) string {
	code := 0
	for i := range s {
		code = (31*code + int(s[i])) % 1291
	}
	if code < 36 {
		return "0" + strconv.FormatInt(int64(code), 36)
	}
	return strconv.FormatInt(int64(code), 36)
}

func (b *brewer) pack(slot int) string {
	parts := []string{"c1", b.r.code(), strconv.FormatInt(b.served.Unix()-int64(b.wait), 36), strconv.FormatInt(int64(slot+1), 36)}
	for _, sec := range b.sips {
		parts = append(parts, strconv.FormatInt(sec, 36))
	}
	body := strings.Join(parts, ".")
	return body + "." + checkTag(body)
}

func unpack(text string) (pocket, bool) {
	s := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(text)), "/"), "cup ")
	parts := strings.Split(strings.Join(strings.Fields(s), ""), ".")
	last := len(parts) - 1
	if last < 4 || parts[0] != "c1" || checkTag(strings.Join(parts[:last], ".")) != parts[last] {
		return pocket{}, false
	}
	r, ok := parseRecipe(parts[1])
	if !ok || last-4 > int(math.Ceil(r.extract().Cup/12)) {
		return pocket{}, false
	}
	var values []int64
	for _, token := range parts[2:last] {
		if len(token) == 0 || len(token) > 7 || token[0] == '+' || token[0] == '-' {
			return pocket{}, false
		}
		n, err := strconv.ParseInt(token, 36, 64)
		if err != nil {
			return pocket{}, false
		}
		values = append(values, n)
	}
	x := pocket{recipe: r, start: values[0], slot: int(values[1]) - 1, sips: values[2:]}
	if x.slot >= 0 && (x.slot >= len(samples.Dinner.Slots) || samples.Dinner.Slots[x.slot]|1 != everyone) {
		return pocket{}, false
	}
	age := time.Now().Unix() - x.start
	if x.start <= 0 || age < -60 {
		return pocket{}, false
	}
	var prev int64
	for _, t := range x.sips {
		if t < prev || t > max(0, age) {
			return pocket{}, false
		}
		prev = t
	}
	return x, true
}

func (b *brewer) unpack(x pocket) {
	b.repeat(x.recipe)
	b.served = time.Unix(x.start, 0)
	b.sips = x.sips
	b.describeSip()
}
