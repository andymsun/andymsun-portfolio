// Package home holds the public portfolio shared by the website and SSH.
package home

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"
)

const SSH = "ssh ssh.andymsun.com"

type Entry struct {
	Name, Role, Date, Detail string
}

type Link struct {
	Text, URL string
}

type Page struct {
	ID, Title, Label, Hint string
	Aliases, Body, Items   []string
	Entries                []Entry
	Links                  []Link
}

//go:embed book.json
var source []byte

var (
	book  []Page
	index []Page
	pages = make(map[string]Page)
)

func init() {
	if err := json.Unmarshal(source, &book); err != nil {
		panic(err)
	}
	for i, p := range book {
		for _, link := range p.Links {
			book[i].Aliases = append(book[i].Aliases, link.URL)
		}
	}
	index = append(book, extras...)
	for _, page := range index {
		if page.Label == "" {
			page.Label = page.Title
		}
		pages[page.ID] = page
	}
}

func words(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

func query(command string) string {
	key := words(strings.TrimSuffix(strings.TrimSpace(command), ".md"))
	for _, prefix := range []string{"cat ", "open ", "cd ", "projects "} {
		key = strings.TrimPrefix(key, prefix)
	}
	return key
}

func find(command string) string {
	key := query(command)
	if key == "readme" {
		return "home"
	}
	if key == "" {
		return ""
	}
	if p, ok := pages[key]; ok && len(p.Body) > 0 {
		return key
	}
	for _, page := range book {
		if key == words(page.Title) || key == words(page.Label) {
			return page.ID
		}
		for _, alias := range page.Aliases {
			if key == words(alias) {
				return page.ID
			}
		}
	}
	return ""
}

func contacts() []string {
	var lines []string
	for _, l := range pages["contact"].Links {
		lines = append(lines, l.Text)
	}
	return lines
}

func (l Link) address() string {
	if !strings.Contains(l.URL, ":") {
		return "https://andymsun.com/" + l.URL
	}
	return l.URL
}

func (p Page) text() string {
	var parts []string
	parts = append(parts, p.Title)
	if p.ID == "resume" {
		parts = append(parts, strings.Join(contacts(), "  ·  "))
	}
	parts = append(parts, p.Body...)
	if p.ID == "why" {
		parts = append(parts, SSH)
	}
	for _, e := range p.Entries {
		head := e.Name
		if e.Role != "" {
			head += "  ·  " + e.Role + "  ·  " + e.Date
		}
		parts = append(parts, head+"\n"+e.Detail)
	}
	for _, l := range p.Links {
		if p.ID == "contact" {
			parts = append(parts, l.Text)
		} else {
			parts = append(parts, l.Text+"  "+l.address())
		}
	}
	return strings.Join(parts, "\n\n")
}

// Read returns only authored text. An SSH exec request is a page name, never
// a shell command, even when the client also asked for a terminal.
func Read(command string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "", "plain", "read", "all", "/plain", "/read":
		var parts []string
		for _, p := range book {
			parts = append(parts, p.text())
		}
		return strings.Join(parts, "\n\n-----\n\n"), true
	case "help", "/help", "?":
		return SSH + "  ·  interactive room\n" + SSH + " plain  ·  read everything\n" +
			SSH + " projects  ·  list projects\n" + SSH + " resume  ·  résumé\n" +
			SSH + " contact  ·  email and links", true
	}
	cmd, args := splitLine(command)
	switch cmd {
	case "check":
		return checkDraft(args), true
	case "grep", "find":
		return grep(args), true
	case "tree", "ls", "dir":
		return listFiles(cmd, "", args), true
	case "pwd":
		return "~/", true
	}
	page, ok := pages[find(command)]
	if !ok {
		return "i couldn’t find that page. try " + SSH + " help", false
	}
	text := page.text()
	for _, id := range page.Items {
		p := pages[id]
		text += "\n\n" + SSH + " " + id + "  ·  " + p.Label
		if p.Hint != "" {
			text += " / " + p.Hint
		}
	}
	return text, true
}
