package home

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var roasts = []string{"light", "medium", "dark"}

// The code is shared with web/recipe.js. Pauses record the scale reading at
// each 12-second rest, so replay is independent of frame rate and latency.
type recipe struct {
	dose, grind, temp, roast    int
	bloom, seconds, water, rate int
	rests                       []int
}

func (r recipe) code() string {
	s := fmt.Sprintf("v1-%d-%d-%d-%d-%d-%d-%d-%d", r.dose, r.grind, r.temp, r.roast, r.bloom, r.seconds, r.water, r.rate)
	for _, g := range r.rests {
		s += "-" + strconv.Itoa(g)
	}
	return s
}

var codePrefix = regexp.MustCompile(`(?i)^(?:/?(?:brew|coffee)\s+)?v[0-9]+-`)

func parseRecipe(text string) (recipe, bool) {
	fields := strings.Fields(strings.ToLower(text))
	if len(fields) > 1 && (fields[0] == "brew" || fields[0] == "/brew" || fields[0] == "coffee" || fields[0] == "/coffee") {
		fields = fields[1:]
	}
	// Copying a receipt from a narrow terminal includes line breaks and padding.
	tokens := strings.Split(strings.Join(fields, ""), "-")
	if len(tokens) < 9 || len(tokens) > 13 || tokens[0] != "v1" {
		return recipe{}, false
	}
	values := make([]int, len(tokens)-1)
	for i, t := range tokens[1:] {
		if len(t) < 1 || len(t) > 3 || t[0] < '0' || t[0] > '9' {
			return recipe{}, false
		}
		n, err := strconv.Atoi(t)
		if err != nil {
			return recipe{}, false
		}
		values[i] = n
	}
	r := recipe{values[0], values[1], values[2], values[3], values[4], values[5], values[6], values[7], values[8:]}
	in := func(n, lo, hi int) bool { return n >= lo && n <= hi }
	if !in(r.dose, 12, 24) || !in(r.grind, 1, 9) || !in(r.temp, 85, 99) || !in(r.roast, 1, 3) ||
		!in(r.bloom, 2*r.dose, 4*r.dose) || !in(r.seconds, (r.bloom+5)/6, 90) ||
		!in(r.water, 12*r.dose, 20*r.dose) || !in(r.rate, 3, 9) {
		return recipe{}, false
	}
	prev := r.bloom
	for _, g := range r.rests {
		if g <= prev || g > r.water {
			return recipe{}, false
		}
		prev = g
	}
	return r, true
}

type extraction struct {
	Pending, Drain, Elapsed        float64
	Soluble, Cup, TDS, Temperature float64
}

func (r recipe) extract() extraction {
	dose := float64(r.dose)
	permeability := .21 * math.Exp(.155*float64(r.grind-5)) * math.Pow(18/dose, .4) * math.Pow(float64(r.temp)/94, .85)
	capacity := 1.85 * dose
	var retained, pool, elapsed, contact float64
	// Integrate flow proportional to sqrt(water above the bed). A gram of
	// water takes 1/rate seconds to pour; the grounds absorb water first.
	flow := func(dt float64) {
		s := max(0, math.Sqrt(pool)-permeability*dt/2)
		after := s * s
		head := (pool + after) / 2
		contact += dt * (retained / capacity) * (.22 + .78*head/(head+18))
		pool = after
		elapsed += dt
	}
	for g := 1; g <= r.water; g++ {
		absorbed := min(1, capacity-retained)
		retained += absorbed
		pool += 1 - absorbed
		if g <= r.bloom {
			flow(1. / 6)
		} else {
			flow(1 / float64(r.rate))
		}
		if g == r.bloom {
			flow(max(0, float64(r.seconds)-elapsed))
		}
		if slices.Contains(r.rests, g) {
			flow(12)
		}
	}
	pending, drain := pool, 2*math.Sqrt(pool)/permeability
	for s := 0; s < int(drain); s++ {
		flow(1)
	}
	flow(drain - math.Floor(drain))
	energy := contact * math.Exp(.055*float64(5-r.grind)+.026*float64(r.temp-94)+.125*float64(r.roast-2))
	bloomFactor := .86 + .09*min(1, float64(r.seconds)/30) + .05*min(1, float64(r.bloom)/(3*dose))
	soluble := (11.5*(1-math.Exp(-energy/14)) + 15.5*(1-math.Exp(-energy/150))) * bloomFactor
	solids := dose * soluble / 100
	cup := float64(r.water) - retained + solids
	temperature := 22 + float64(r.temp-22)*.89*math.Exp(-elapsed/(890*cup/250))
	return extraction{pending, drain, elapsed, soluble, cup, solids / cup * 100, temperature}
}

func (o extraction) verdict() string {
	switch {
	case o.Soluble < 18:
		return "sharp"
	case o.Soluble > 22:
		return "dry"
	case o.TDS < 1.15:
		return "thin"
	case o.TDS > 1.65:
		return "heavy"
	default:
		return "sweet"
	}
}

func (r recipe) advice(o extraction) string {
	if r.seconds < 22 && o.Soluble < 20 {
		return "let it bloom for 30 s. see if the sharp edge softens."
	}
	if 2*r.bloom < 5*r.dose {
		return fmt.Sprintf("wet the whole bed. try %d g for the bloom.", 3*r.dose)
	}
	switch o.verdict() {
	case "sharp":
		if r.grind < 3 {
			return "try hotter water on the next cup."
		}
		return "go a click finer. give the water more time."
	case "dry":
		if r.grind > 7 {
			return "try a cooler kettle."
		}
		return "go a click coarser. let the bed drain faster."
	case "thin":
		return "same grind, less water. i’d try a 1:16."
	case "heavy":
		return "try a little more water with the same dose."
	default:
		return "save this one. i would absolutely forget the settings."
	}
}
