package app

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	_ "time/tzdata"
)

// A step is one unit of the agent's output. Handlers return a list of them
// and the model plays them back on a timer so the terminal feels alive.
type stepKind int

const (
	stThink    stepKind = iota // spinner for ms
	stSay                      // stream text at cps
	stTool                     // "⏺ Fn(arg)" then "⎿ result"
	stCard                     // a project card, instantly
	stWelcome                  // Espresso greets the visitor
	stRaw                      // a pre-rendered block, instantly
	stPause                    // wait ms
	stType                     // type text into the prompt, then submit it
	stBootDone                 // hand the prompt to the user
	stQuit                     // leave
	stAnim                     // an animation in the live slot for ms
	stAgents                   // parallel subagents, then done
	stAsk                      // the feedback prompt; done when answered
	stPick                     // a picker menu; done when closed
)

type step struct {
	kind         stepKind
	text         string
	style        string // "", "ok", "clay" for the ⏺ colour
	ms           int
	cps          int
	fn, arg, res string
	proj         *Project
	agents       []subagent
	pick         *picker
}

func think(ms int) step             { return step{kind: stThink, ms: ms} }
func say(t string) step             { return step{kind: stSay, text: t, cps: 320} }
func sayAs(t, style string) step    { return step{kind: stSay, text: t, cps: 320, style: style} }
func tool(fn, arg, res string) step { return step{kind: stTool, fn: fn, arg: arg, res: res} }
func card(p *Project) step          { return step{kind: stCard, proj: p} }
func raw(t string) step             { return step{kind: stRaw, text: t} }
func pause(ms int) step             { return step{kind: stPause, ms: ms} }
func typeIn(t string) step          { return step{kind: stType, text: t} }

func randVerb() string { return Verbs[rand.Intn(len(Verbs))] }

var chicago = func() *time.Location {
	zone, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}
	return zone
}()

func greeting(t time.Time) string {
	switch h := t.In(chicago).Hour(); {
	case h < 5:
		return "still up?"
	case h < 12:
		return "good morning"
	case h < 18:
		return "good afternoon"
	default:
		return "good evening"
	}
}

// bootSteps is the autoplayed session everyone sees on connect.
func bootSteps() []step {
	s := []step{raw("conn"), pause(240), {kind: stWelcome, ms: 740},
		typeIn("who is andy?"), think(650), say(About[0]), pause(180),
		typeIn("/now"), think(400), tool("Bash", "ps -o pid,stat,tag,cmd", fmt.Sprintf("%d processes", len(Now))), raw("now-preview"),
		sayAs("try /projects or ask me something.", "ok"),
		step{kind: stBootDone}}
	return s
}

// handle turns a submitted line into steps.
func (m *Model) handle(text string) []step {
	text = strings.TrimSpace(text)
	cmd := strings.ToLower(strings.Fields(text + " ")[0])
	switch cmd {
	case "/help", "?":
		return []step{raw("help"), sayPlain("Or just ask something. I only know about Andy. Type / and keep typing to filter the menu.")}
	case "/now":
		return []step{think(500), tool("Bash", "ps -o pid,stat,tag,cmd", fmt.Sprintf("%d processes", len(Now))), raw("now")}
	case "/experience", "/history", "/cv":
		return []step{think(400), tool("Bash", "git log --all --oneline --date=short", fmt.Sprintf("%d entries", len(Experiences))), raw("experience")}
	case "/about":
		s := []step{think(900), tool("Read", "about.md", "Read 18 lines")}
		for _, p := range About {
			s = append(s, say(p))
		}
		return append(s, say("try /projects for things i’ve made or /experience for my work history."))
	case "/projects":
		arg := ""
		if f := strings.Fields(text); len(f) > 1 {
			arg = strings.ToLower(strings.Join(f[1:], " "))
		}
		if arg == "all" {
			names := make([]string, len(Projects))
			for i, p := range Projects {
				names[i] = strings.ToLower(p.Name)
			}
			s := []step{think(600), say(fmt.Sprintf("Spawning %d Explore subagents, one per project.", len(Projects))), agents(names...)}
			for i := range Projects {
				p := &Projects[i]
				s = append(s, tool("Read", p.File, fmt.Sprintf("Read %d lines", p.Lines)), card(p))
			}
			return append(s, sayAs("All of them. Green shipped, yellow in progress, red abandoned; the abandoned one stays in the list on purpose.", "ok"))
		}
		if arg != "" {
			for i := range Projects {
				p := &Projects[i]
				if strings.Contains(strings.ToLower(p.Name), arg) {
					return []step{tool("Read", p.File, fmt.Sprintf("Read %d lines", p.Lines)), card(p)}
				}
			}
			return []step{say("No project called " + arg + ". /projects opens the list.")}
		}
		return []step{pickStep(m.projectPicker())}
	case "/config":
		return []step{pickStep(m.configPicker())}
	case "/agents":
		return []step{raw("agents")}
	case "/mcp":
		return []step{think(400), raw("mcp")}
	case "/skills":
		return []step{raw("skills")}
	case "/skill":
		name := ""
		if f := strings.Fields(text); len(f) > 1 {
			name = strings.ToLower(f[1])
		}
		switch name {
		case "speedcubing":
			return []step{tool("Skill", "speedcubing", "loaded"), say("3x3, CFOP, sub-20 on a good day. The cube is the only thing on his desk that gets solved on schedule.")}
		case "mandarin":
			return []step{tool("Skill", "mandarin", "loaded"), say("Native. Flushing does that. 你好, and no, this program does not speak it beyond this line.")}
		case "typing":
			return []step{tool("Skill", "typing", "loaded"), say("Fast, and on a tap-dance keyboard layout of his own, because a normal one was not an interesting enough problem.")}
		case "photography":
			return []step{tool("Skill", "photography", "loaded"), say("Film when there is time, phone when there is not. Mostly courts, coffee, and the 7 train.")}
		case "badminton":
			return m.handle("/badminton")
		case "caffeine":
			return m.handle("/coffee")
		}
		return []step{pickStep(m.skillPicker())}
	case "/effort":
		lvl := ""
		if f := strings.Fields(text); len(f) > 1 {
			lvl = strings.ToLower(f[1])
		}
		if _, ok := effortFactor[lvl]; !ok {
			return []step{pickStep(m.effortPicker())}
		}
		m.effort = lvl
		msg := map[string]string{"low": "Effort: low. Short answers, short spinners.", "medium": "Effort: medium. The default.", "high": "Effort: high. Longer spinners, same Andy.", "max": "Effort: max. Ultrathink engaged. The token counter will now be ridiculous."}[lvl]
		return []step{think(500), say(msg)}
	case "/tab":
		arg := ""
		if f := strings.Fields(text); len(f) > 1 {
			arg = strings.ToLower(f[1])
		}
		switch arg {
		case "new":
			m.newTab()
			return nil
		case "next":
			m.switchTab((m.active + 1) % len(m.tabs))
			return nil
		case "prev":
			m.switchTab((m.active - 1 + len(m.tabs)) % len(m.tabs))
			return nil
		case "close":
			if !m.closeTab() {
				return []step{sayPlain("That is the last tab. Ctrl-C twice leaves.")}
			}
			return nil
		}
		if n := atoiSafe(arg); n >= 1 && n <= len(m.tabs) {
			m.switchTab(n - 1)
			return nil
		}
		return []step{pickStep(m.tabPicker())}
	case "/status":
		return []step{raw("status")}
	case "/doctor":
		return []step{think(700), raw("doctor")}
	case "/login":
		return []step{think(900), raw("login")}
	case "/feedback":
		return []step{step{kind: stAsk}}
	case "/inbox":
		if !m.sess.Owner {
			return []step{say("Owner only. Feedback is real and goes to a file Andy reads; connect with his key to see it here.")}
		}
		return []step{tool("Read", feedbackFile, "feedback log"), raw("inbox")}
	case "/contact":
		return []step{think(500), tool("Read", "contact.md", "Read 4 lines"), raw("contact")}
	case "/web":
		return []step{think(500), tool("Bash", "open https://andymsun.com", "cannot open a browser from in here. it is the same agent with more pixels:"), raw("web")}
	case "/agent":
		arg := ""
		if f := strings.Fields(text); len(f) > 1 {
			arg = strings.ToLower(f[1])
		}
		if _, ok := Personas[arg]; !ok {
			return []step{pickStep(m.agentPicker())}
		}
		m.setPersona(arg)
		return []step{raw("welcome"), say("Now dressed as " + m.p.Name + ". Same Andy underneath.")}
	case "/whoami":
		return []step{think(300), tool("Bash", "whoami; who am i; tput cols lines", "3 commands"), raw("whoami")}
	case "/uptime":
		return []step{tool("Bash", "uptime", "1 line"), raw("uptime")}
	case "/context":
		return []step{raw("context")}
	case "/pet":
		return []step{anim("pet", 1200)}
	case "/coffee":
		m.cups++
		return []step{anim("brew", 2600), sayAs(fmt.Sprintf("brewed · %d cups", m.cups), "ok")}
	case "/fortune":
		return []step{tool("Bash", "fortune andy", "1 fortune"), say(Fortunes[rand.Intn(len(Fortunes))])}
	case "/badminton":
		return []step{say("Open gym. You serve."), anim("rally", 5200), sayAs("21–19, Andy. He plays every open gym; you played one rally.", "ok")}
	case "/matrix":
		return []step{anim("matrix", 3200), sayPlain("Wake up, Andy. The statutes have you.")}
	case "/resume":
		return append([]step{say("Nothing to resume; you were here the whole time. The other kind of résumé:")}, m.handle("/experience")...)
	case "/party":
		return m.partySteps()
	case "/model":
		return []step{pickStep(m.modelPicker())}
	case "/cost":
		secs := int(m.uptime().Seconds())
		return []step{say(fmt.Sprintf("Session: %ds wall time, ≈ %.1f coffees, $0.00. Andy is a student; this runs on a €5 VPS.", secs, float64(secs)/900+1))}
	case "/replay":
		m.transcript = nil
		m.booting = true
		return bootSteps()
	case "/clear":
		m.transcript = nil
		return []step{raw("welcome")}
	case "/exit", "/quit":
		bye := "have a good one."
		if h := time.Now().In(chicago).Hour(); h >= 19 || h < 5 {
			bye = "good night. thanks for stopping by."
		}
		return []step{sayAs(bye, "clay"), pause(900), step{kind: stQuit}}
	}
	if strings.HasPrefix(text, "/") {
		return []step{say(fmt.Sprintf("Unknown command: %s. /help lists the real ones.", text))}
	}
	if s := m.shell(text); s != nil {
		return s
	}
	return chat(text)
}

func chat(text string) []step {
	t := strings.ToLower(text)
	has := func(ws ...string) bool {
		for _, w := range ws {
			if strings.Contains(t, w) {
				return true
			}
		}
		return false
	}
	th := think(700 + rand.Intn(700))
	for i := range Projects {
		p := &Projects[i]
		name := strings.ToLower(p.Name)
		slug := strings.TrimSuffix(strings.TrimPrefix(p.File, "projects/"), ".md")
		if has(append(strings.Split(name, " / "), slug)...) {
			return []step{th, card(p)}
		}
	}
	if has("jpmorgan", "jpmc", "summer 2027") {
		return []step{th, say("incoming software engineer program intern at JPMorganChase · summer 2027.")}
	}
	for _, e := range Experiences {
		if has(strings.ToLower(e.Org)) {
			return []step{th, say(e.Org + " — " + e.Title + ". " + e.Line)}
		}
	}
	switch {
	case has("who is andy", "about andy"):
		return []step{th, say(About[0]), say(About[1])}
	case has("charta"):
		return []step{th, say("i started at Charta Health in october 2026 as a Forward Deployed Engineer Intern.")}
	case has("why ssh", "ssh?", "why a terminal", "why terminal"):
		return []step{th, say("i thought it would be funny if you could ssh into my website. then i had to figure out how to ssh into my actual server.")}
	case has("coffee"):
		return []step{th, say("for a pour over i usually start with 18 g of coffee and 288 g of water.")}
	case has("sleep"):
		return []step{th, say("i’ll leave the terminal running.")}
	case has("badminton"):
		return []step{th, say("i play at uchicago and help run open gym. i also work on the court board.")}
	case has("hire", "job", "intern", "recruit", "resume", "cv"):
		return []step{th, say("i graduate in june 2028. /experience has my work history. email is easiest, andymsun@uchicago.edu.")}
	case has("hello", "hi ", "hey", "yo"):
		return []step{th, say("hey, i’m andy. feel free to look around. /projects is a good place to start.")}
	case has("who are you", "what are you", "what is this"):
		return []step{th, say("A terminal agent that only knows about one person. Type / to see what I can do, or ask why ssh.")}
	case has("hci", "interaction", "interface"):
		return []step{th, say(About[1]), say(About[2])}
	case has("claude", "anthropic", "copy"):
		return []step{th, say("Inspired by, not affiliated with. The prompt box, the ⏺ bullets, and the spinner verbs are a homage. The content is all Andy.")}
	}
	return []step{th, say("I only know things about Andy. Try /now, /projects, or ask \"why ssh?\"")}
}

// partySteps is what the Konami code (or /party) does.
func (m *Model) partySteps() []step {
	if m.party {
		m.party = false
		return []step{sayPlain("Party off. The verbs are calm again.")}
	}
	m.party = true
	return []step{anim("confetti", 2200), sayAs("↑↑↓↓←→←→BA. Andy mode. The header is a rainbow now and the spinner has lost its mind. /party turns it off.", "clay")}
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	if s == "" {
		return -1
	}
	return n
}
