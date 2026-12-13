package app

// Public portfolio content, refreshed November 11, 2026.

const SSHCommand = "ssh ssh.andymsun.com"

var About = []string{
	"hey, i’m andy. i’m from queens and i study cs and applied math at uchicago.",
	"i play badminton and help run the club. i also work on the board we use at open gym.",
	"when i’m waiting to play, i want to glance up and see which court to walk to and who i’m playing with. that’s the part of human-computer interaction i like working on.",
	"outside of that, i like making music, taking photos and making coffee.",
}

type Project struct {
	File   string
	Lines  int
	Name   string
	Year   string
	Status string // shipped, live, in use, wip, paused, abandoned, done
	Blurb  string
	Body   string
	Stack  []string
	Links  [][2]string
}

var Projects = []Project{
	{File: "projects/when2eat.md", Lines: 15, Name: "When2eat", Year: "2026", Status: "live",
		Blurb: "find a night everyone’s free",
		Body:  "i wanted to find a time for six of us to get dinner without sending another “what about thursday?” you can see who’s free at each time, suggest a restaurant and pick a reservation without losing the earlier votes.",
		Stack: []string{"JavaScript", "Cloudflare Pages", "D1", "Python", "Flask", "SQLite"},
		Links: [][2]string{{"web", "eat.andymsun.com"}}},
	{File: "projects/andy-code.md", Lines: 15, Name: "Andy Code", Year: "2026", Status: "in use",
		Blurb: "an agent harness i live in",
		Body:  "i named the models after coffee. the one i use to write code runs in my terminal and on macOS. i can switch models, check how much context i have left and ask for a second opinion on a change.",
		Stack: []string{"Python", "macOS"}},
	{File: "projects/compass.md", Lines: 15, Name: "Paritii Compass", Year: "2026", Status: "done",
		Blurb: "find campus resources and request help",
		Body:  "we built this at Code for Good in brooklyn. students can look for opportunities and ask an advisor for help. i worked on the React interface and FastAPI backend, including sign-in and an optional voice interface.",
		Stack: []string{"React", "TypeScript", "FastAPI", "Python", "Firebase", "SQLite"}},
	{File: "projects/backlight.md", Lines: 15, Name: "Backlight", Year: "2026", Status: "in use",
		Blurb: "desk lights that follow my screen and music",
		Body:  "i wanted the lights behind my desk to pick up the colors on my screen. i made a mac menu bar app that controls a USB light strip. it can also follow music or use the colors from an album cover.",
		Stack: []string{"Swift", "Python", "ScreenCaptureKit", "WKWebView", "USB HID"}},
	{File: "projects/cua.md", Lines: 15, Name: "CUA / Andy Barista", Year: "2026", Status: "wip",
		Blurb: "a second cursor for my mac",
		Body:  "i wanted to keep using my mouse while an agent worked in another window. the mac app gives it a separate pointer. it can show me where to click or ask to do it for me.",
		Stack: []string{"Swift", "Node.js", "MCP", "Playwright", "Accessibility", "ScreenCaptureKit"},
		Links: [][2]string{{"source", "github.com/andymsun/cua-bridge"}}},
	{File: "projects/samoa.md", Lines: 15, Name: "SAMOA", Year: "2026", Status: "wip",
		Blurb: "merge edits from multiple models",
		Body:  "one model fixes the day in an announcement. another fixes the court. how do i keep both edits? at CUNY College of Staten Island i write experiments comparing edits to individual spans of text with combining whole answers.",
		Stack: []string{"Python", "LLM evaluation", "multi-agent systems"}},
	{File: "projects/lawvics.md", Lines: 31, Name: "Lawvics", Year: "2026", Status: "shipped",
		Blurb: "500,000 Statutes. 50 States. In under 5 Minutes.",
		Body:  "i built Lawvics for a hackathon at uchicago. it searches each state separately, checks the citations and flags laws that might have been repealed. the map fills in as the results come back.",
		Stack: []string{"Next.js 16", "React 19", "TypeScript", "Vercel AI SDK", "Zod", "Zustand", "D3"},
		Links: [][2]string{{"source", "github.com/andymsun/lawvics"}, {"demo", "lawvics.vercel.app"}}},
	{File: "projects/rivendell.md", Lines: 22, Name: "Rivendell", Year: "2026", Status: "paused",
		Blurb: "track planes, ships and satellites",
		Body:  "i put flights, ships and satellites on a globe. then i tried following a single plane. i spent a lot of time figuring out what to hide as you zoom out.",
		Stack: []string{"Next.js", "TypeScript", "React", "Three.js", "Google 3D Tiles"}},
	{File: "projects/sshfolio.md", Lines: 27, Name: "sshfolio", Year: "2026", Status: "live",
		Blurb: "the terminal you’re using right now",
		Body:  "i thought it would be funny if you could ssh into my website. then i had to figure out how to ssh into my actual server. i moved my login to another port. yours opens this Go program.",
		Stack: []string{"Go", "bubbletea", "wish", "lipgloss"},
		Links: [][2]string{{"source", "github.com/andymsun/andymsun-portfolio"}, {"web", "andymsun.com"}}},
	{File: "projects/psiren.md", Lines: 24, Name: "pSiren", Year: "2026 –", Status: "wip",
		Blurb: "swap the vocals in a song",
		Body:  "i wanted to change who’s singing without changing the rest of the song. separating the vocals also pulls out bits of the room and the instruments. i’m still working on instrument swaps.",
		Stack: []string{"Python", "PyTorch (MPS)", "Mel-Band Roformer", "RVC"}},
	{File: "projects/badminton.md", Lines: 12, Name: "UChicago Badminton", Year: "2026 –", Status: "live",
		Blurb: "see who’s up next at open gym",
		Body:  "i work on the club website and the board that shows who’s playing next. i get to see what’s confusing every time we play.",
		Stack: []string{"Node.js", "Keycloak", "Docker", "GitHub Actions"},
		Links: [][2]string{{"web", "badminton.rso.uchicago.edu"}}},
	{File: "projects/spore-in-space.md", Lines: 19, Name: "Spore in Space", Year: "2026", Status: "shipped",
		Blurb: "survive 283 days in orbit as a moss spore",
		Body:  "for my biology final i made a browser game where you’re a moss spore. the 283 days come from a study of spores that spent that long outside the international space station.",
		Stack: []string{"HTML", "CSS", "JavaScript", "Cloudflare Pages"},
		Links: [][2]string{{"play", "283days.pages.dev"}}},
	{File: "projects/imc-prosperity.md", Lines: 16, Name: "IMC Prosperity 4", Year: "2026", Status: "done",
		Blurb: "replay trades after each round",
		Body:  "after each round i had a list of trades i wished i’d made. i wrote a python backtester to see how they would’ve gone.",
		Stack: []string{"Python", "NumPy", "Pandas"}},
	{File: "projects/cupboard-companion.md", Lines: 18, Name: "Cupboard Companion", Year: "2026", Status: "shipped",
		Blurb: "track groceries from a photo",
		Body:  "if i save a recipe that calls for two eggs, i still have two eggs. if i cook it, i don’t. this app recognizes groceries in a photo and updates the pantry when i cook.",
		Stack: []string{"JavaScript", "vision models", "GitHub Pages"}},
	{File: "projects/sophisticated-style.md", Lines: 21, Name: "sophisticated.style", Year: "2026", Status: "paused",
		Blurb: "try out type and spacing",
		Body:  "how much tighter is “a little tighter”? i made a canvas where i can adjust the type and spacing and export those choices as a DESIGN.md.",
		Stack: []string{"TypeScript", "React", "a compiler for taste"}},
	{File: "projects/spatial-creator-suite.md", Lines: 14, Name: "Spatial Creator Suite", Year: "2026", Status: "paused",
		Blurb: "a darkroom and mixing desk for XREAL glasses",
		Body:  "i designed a photo darkroom and an audio mixing stage for XREAL glasses. i got as far as figuring out how the same gestures could work in both.",
		Stack: []string{"design", "XREAL", "a gesture engine on paper"}},
	{File: "projects/tapdance.md", Lines: 17, Name: "TapDance", Year: "2025 –", Status: "paused",
		Blurb: "practice typing on my keyboard layout",
		Body:  "i wanted to practice typing on my keyboard layout. i ended up making a few different ways to practice.",
		Stack: []string{"JavaScript", "HTML", "CSS"}},
	{File: "projects/betelgeuse.md", Lines: 13, Name: "Betelgeuse", Year: "2026", Status: "abandoned",
		Blurb: "an unfinished browser in rust",
		Body:  "i tried building a browser interface in rust with Slint and Dioxus. i stopped in march.",
		Stack: []string{"Rust", "Slint", "Dioxus"}},
	{File: "projects/sprout.md", Lines: 11, Name: "Sprout", Year: "2023 – 2024", Status: "done",
		Blurb: "a high school plan for a tutoring service",
		Body:  "five of us wrote this in high school. we worked out what a local tutoring service would offer, how we’d run it and what it would cost.",
		Stack: []string{"a plan", "a team of five"}},
}

var Verbs = []string{"Caffeinating", "Percolating", "Not sleeping", "Reticulating", "Pondering", "Compiling", "Mulling", "Brewing", "Vibing", "Herding statutes", "Smashing", "Noodling", "Marinating", "Cogitating", "Clearing the court", "Simmering", "Shucking", "Debugging life", "Transmuting", "Honking"}

var Glyphs = []string{"·", "✢", "✳", "✶", "✻", "✽", "✻", "✶", "✳", "✢"}

// Now is /now: a process table. PIDs are arbitrary but stable; status is honest.
type Proc struct{ PID, Status, Tag, What, Note string }

// Charta Health, JPMorganChase, CUNY CSI, When2eat, Andy Code and badminton.
var startupPIDs = []string{"0610", "0620", "0301", "0630", "0631", "0090"}

var Now = []Proc{
	{"0610", "running", "job", "Charta Health", "Forward Deployed Engineer Intern"},
	{"0214", "running", "job", "KindEd", "software engineering intern · 2026 –"},
	{"0620", "incoming", "job", "JPMorganChase", "SWE intern · summer 2027"},
	{"0301", "running", "research", "CUNY CSI", "span-aware mixture of agents"},
	{"0333", "running", "cohort", "Financial Markets", "Booth coursework · 2025 –"},
	{"0630", "live", "project", "When2eat", "so… does thursday work?"},
	{"0631", "in use", "project", "Andy Code", "an agent harness i live in"},
	{"0640", "in use", "project", "Backlight", "ambient lighting for mac"},
	{"0650", "wip", "project", "CUA / Andy Barista", "desktop companion"},
	{"0546", "live", "project", "sshfolio", "this terminal"},
	{"0402", "wip", "project", "pSiren", "separating vocals and instruments"},
	{"0090", "daily", "life", "badminton", "badminton! badminton!"},
}

// Experience is the full log: every job, research post, cohort, program,
// honor, and high-school role. /experience prints it like git log.
type Experience struct {
	Kind, Org, Title, Start, End, Line string // End "" means present
}

var Experiences = []Experience{
	// jobs
	{"job", "JPMorganChase", "incoming software engineer program intern", "2027-06", "2027-08", "New York Metro · summer 2027."},
	{"job", "Charta Health", "Forward Deployed Engineer Intern", "2026-10", "", "started October 7, 2026."},
	{"job", "TipTop Technologies", "software engineering intern", "2026-06", "2026-08", "developed native iOS features, interface theming, and accessibility improvements in Swift and TypeScript. Built Live Activity and Dynamic Island support and fixed bugs affecting session continuity and navigation."},
	{"job", "KindEd", "software engineering intern", "2026-03", "", "develop classroom experiences, role-based portals, and reporting tools across a K–12 education platform. Built real-time collaboration with Django Channels, WebSockets, and Redis, and fixed access-control bugs affecting data isolation."},
	{"job", "LawBandit", "software engineering intern", "2026-03", "2026-05", "a library of 25+ modular UI components standardising the front end of a legal AI adoption manual."},
	{"job", "Scale AI", "prompt engineer (contract)", "2025-05", "ended", "evaluated pre-release language models, documented failures and trained contributors across four teams."},
	{"job", "CareLumi", "software engineering intern", "2025-09", "2025-12", "fine-tuned domain LLMs behind a multi-agent clinical documentation system; production AWS infrastructure (S3, EC2, Cognito, Neptune) for pilot deployments; real pilot data in the evaluation pipeline."},
	// research
	{"research", "CUNY College of Staten Island", "undergraduate researcher, advised by Prof. Yumei Huo and Prof. Tianxiao Zhang", "2026-05", "", "Span-Aware Mixture of Agents: extending layered multi-agent aggregation to span-level selection. Develop code, tests, experiments, and manuscript material for document revision and model-output aggregation. Evaluation validity and performance conclusions remain unresolved."},
	// leadership and cohorts
	{"lead", "Financial Markets Program", "selected cohort member", "2025-07", "", "selective three-year quantitative finance program with coursework at Chicago Booth, weekly workshops, employer visits."},
	{"lead", "UChicago Badminton Club", "logistics officer", "2025-04", "", "dues, registrations, suppliers, inventory, an annual regional tournament for 100+ members; the club site and live play board."},
	{"lead", "Goldman Sachs Virtual Insight Series", "participant", "2025-05", "2025-06", "four-week program on the firm's structure and career paths."},
	{"lead", "Goldman Sachs Possibilities Summit", "participant", "2024-12", "2025-06", "competitive career-development program: risk analysis, data analytics, operations."},
	{"lead", "Trott Emerging Business Leaders", "selected cohort member", "2024-09", "2025-05", "one-year business-acumen cohort; TEBL Scholar; TEBL Google Professional Certificate grant."},
	// UChicago programs
	{"program", "San Francisco Tech & AI Trek", "UChicago", "2026-03", "2026-03", "a week of Bay Area startups and labs."},
	{"program", "AI Integration Program", "UChicago", "2026-01", "2026-03", "winter 2026."},
	{"program", "Succeeding in the Entrepreneurial Workplace", "UChicago, advanced cohort", "2026-01", "2026-03", "winter 2026."},
	{"program", "Berlin & Frankfurt STEM & Startups Trek", "UChicago", "2025-12", "2025-12", "a week of German startups and research institutes."},
	// honors
	{"honor", "Odyssey Scholar · First Phoenix Scholar · QuestBridge Scholar", "UChicago", "2024-09", "", "first-generation, low-income scholarships; QuestBridge National College Match, December 2023."},
	{"honor", "Financial Markets Scholar · TEBL Scholar", "UChicago", "2024-09", "", "with the cohorts above."},
	{"honor", "AP Scholar · ARISTA National Honor Society · Principal's Honor Roll · Regents Mastery", "Queens High School for the Sciences at York College", "2020-09", "2024-06", "4.00 GPA, Advanced Regents Diploma."},
	// high school
	{"school", "Queens Youth Volunteering Community", "founding member and volunteer", "2021-11", "2024-06", "helped grow the organisation to 300+ members."},
	{"school", "QHSS Model United Nations", "secretary and delegate", "2021-09", "2024-06", "competitive conference team."},
	{"school", "NYPD PSA 9", "communications assistant", "2023-07", "2023-08", "planned and attended community outreach events."},
	{"school", "Ivy Road Prep", "teaching assistant", "2022-07", "2022-11", "200+ hours of teaching assistance."},
	// education
	{"education", "The University of Chicago", "B.S. computer science + computational and applied mathematics", "2024-09", "2028-06", "expected June 2028. Coursework: mathematical foundations of ML, abstract linear algebra, analysis in Rⁿ, systems programming."},
	{"education", "Queens High School for the Sciences at York College", "Advanced Regents Diploma", "2020-09", "2024-06", "Flushing, Queens; 4.00."},
}

type Command struct{ Name, Desc, Group string }

// Groups keep /help and the slash menu readable as the list grows.
var Groups = []string{"andy", "session", "tools", "fun", "server"}

var Commands = []Command{
	{"/now", "what is running", "andy"},
	{"/projects", "pick one, or all", "andy"},
	{"/experience", "everything, like git log", "andy"},
	{"/about", "who andy is", "andy"},
	{"/contact", "email, github, linkedin", "andy"},
	{"/web", "the one with pixels", "andy"},
	{"/agent", "claude · codex · agy", "session"},
	{"/model", "which andy is this", "session"},
	{"/effort", "low · medium · high · max", "session"},
	{"/config", "settings, cycled in place", "session"},
	{"/tab", "tabs", "session"},
	{"/status", "account and session", "session"},
	{"/cost", "what this session cost", "session"},
	{"/clear", "clear the screen", "session"},
	{"/replay", "replay the intro", "session"},
	{"/exit", "leave", "session"},
	{"/agents", "the roster", "tools"},
	{"/mcp", "connected servers", "tools"},
	{"/skills", "what he can do", "tools"},
	{"/skill", "run one", "tools"},
	{"/doctor", "diagnostics", "tools"},
	{"/login", "there is no login", "tools"},
	{"/feedback", "rate the session", "tools"},
	{"/inbox", "what visitors said (owner)", "tools"},
	{"/help", "this list", "tools"},
	{"/coffee", "brew one", "fun"},
	{"/pet", "say hi to espresso", "fun"},
	{"/badminton", "one rally", "fun"},
	{"/matrix", "you know", "fun"},
	{"/fortune", "a small truth", "fun"},
	{"/party", "you know that too", "fun"},
	{"/whoami", "what the server sees", "server"},
	{"/uptime", "how long this has been up", "server"},
	{"/context", "how full the cups are", "server"},
}
