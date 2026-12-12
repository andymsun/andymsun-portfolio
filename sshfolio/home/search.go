package home

import (
	"sort"
	"strings"
)

var extras = []Page{
	{ID: "terminal", Label: "portfolio terminal", Aliases: []string{"shell", "command line", "tty"}},
	{ID: "help", Label: "keys and commands", Aliases: []string{"commands", "shortcuts"}},
	{ID: "plain", Label: "read in one column", Aliases: []string{"all", "linear", "read", "text"}},
	{ID: "espresso", Label: "the original espresso machine", Aliases: []string{"machine", "tonic", "opus"}},
	{ID: "web", Label: "open the website"},
	{ID: "status", Label: "session details", Aliases: []string{"whoami", "uptime", "visits"}},
	{ID: "classic", Label: "the original terminal", Aliases: []string{"agent", "editor"}},
	{ID: "feedback", Label: "rate the original terminal"},
	{ID: "inbox", Label: "feedback · owner only"},
	{ID: "back", Label: "previous page"},
	{ID: "exit", Label: "leave the room", Aliases: []string{"quit", "logout"}},
}

func search(command string) []string {
	key := query(command)
	type hit struct {
		id   string
		rank int
	}
	var hits []hit
	for _, p := range index {
		rank := 0
		if key == "" {
			rank = 1
		} else if key == p.ID {
			rank = 6
		} else {
			for _, alias := range append([]string{p.ID, p.Title, p.Label}, p.Aliases...) {
				term := words(alias)
				switch {
				case term == "":
					continue
				case key == term:
					rank = max(rank, 5)
				case strings.HasPrefix(term, key):
					rank = max(rank, 4)
				case strings.Contains(term, " "+key) && key != "you" && key != "are" && key != "the":
					rank = max(rank, 3)
				case len(p.Body) > 0 && len(term) > 2 && term != "hello" && term != "hey" && term != "who" && strings.Contains(" "+key+" ", " "+term+" "):
					rank = max(rank, 2)
				}
			}
		}
		if rank > 0 {
			hits = append(hits, hit{p.ID, rank})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].rank > hits[j].rank })
	ids := make([]string, len(hits))
	for i, hit := range hits {
		ids[i] = hit.id
	}
	return ids
}
