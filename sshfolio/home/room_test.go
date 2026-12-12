package home_test

import (
	"regexp"
	"strings"
	"testing"

	"sshfolio/home"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"
)

type visitor struct {
	*home.Model
	t *testing.T
}

func arrive(t *testing.T) visitor {
	return visitor{home.New(termenv.Ascii, 90, 28), t}
}

func (v visitor) press(keys ...tea.KeyType) {
	for _, key := range keys {
		v.Key(tea.KeyMsg{Type: key})
	}
}

func (v visitor) typeIn(text string) {
	v.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
}

func (v visitor) paste(text string) {
	v.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})
}

func (v visitor) see(text string) {
	v.t.Helper()
	screen := strings.Join(strings.Fields(v.View()), " ")
	if !strings.Contains(screen, text) {
		v.t.Fatalf("missing %q in %q", text, screen)
	}
}

func TestPastedShortcutsAreText(t *testing.T) {
	v := arrive(t)
	v.paste("1")
	v.see("quick index")
	v.press(tea.KeyEsc)
	v.typeIn("11")
	v.see("when2eat")
	v.Resize(32, 12)
	v.press(tea.KeyEsc)
	v.paste("/contact")
	v.see("quick index")
	v.press(tea.KeyEnter)
	v.see("andy@andymsun.com")
	v.Resize(80, 24)
	v.paste("you")
	v.see("no match")
	v.press(tea.KeyCtrlU)
	v.typeIn("who are you?")
	v.press(tea.KeyEnter)
	v.see("flushing, queens")
}

func TestCourtEditKeepsPlayersAndUndoRestoresTheBoard(t *testing.T) {
	v := arrive(t)
	v.typeIn("/courts")
	v.press(tea.KeyEnter, tea.KeyEnter, tea.KeyRight, tea.KeyEnter)
	v.see("court 2 with 14, 15, 16")
	v.typeIn("e")
	v.press(tea.KeyLeft)
	v.typeIn("b")
	v.press(tea.KeyEnter)
	v.see("sunday 6 pm")
	v.see("court 4 with 14, 15, 16")
	v.press(tea.KeyEsc)
	v.typeIn("u")
	v.press(tea.KeyEsc)
	v.see("friday 6 pm")
	v.see("court 2 with 14, 15, 16")
}

func TestCupSnapshotSurvivesALaterSipAndANewConnection(t *testing.T) {
	first := arrive(t)
	first.typeIn("11")
	first.press(tea.KeyLeft, tea.KeyDown, tea.KeySpace, tea.KeyEnter)
	first.see("tue 7:00 pm")
	first.paste("brew v1-18-5-94-2-54-30-288-6")
	first.press(tea.KeyEnter, tea.KeySpace)
	first.typeIn("w")
	first.typeIn("c")
	code := regexp.MustCompile(`cup c1\.[a-z0-9.-]+`).FindString(first.View())
	if code == "" {
		t.Fatal("no carry code on receipt")
	}
	first.typeIn("c")
	first.press(tea.KeySpace)
	first.see("234.4 g left")

	second := arrive(t)
	second.paste(code + "x")
	second.see("incomplete cup")
	second.press(tea.KeyEsc)
	second.paste(code)
	second.press(tea.KeyEnter)
	second.see("246.4 g left")
	second.typeIn("c")
	second.see("lift the receipt")
	second.Resize(32, 10)
	second.see("↑↓ scroll")
	second.press(tea.KeyDown, tea.KeyDown, tea.KeyDown)
	second.see("cup c1.")
	second.press(tea.KeyUp, tea.KeyUp, tea.KeyUp)
	second.see("lift the receipt")
	second.press(tea.KeyEnter)
	second.see("tue 7:00 pm")
	first.see("234.4 g left")

	// Picking up a different copy mustn't lose the one on the desk.
	first.paste(code)
	first.press(tea.KeyEnter)
	first.see("246.4 g left")
	first.typeIn("m")
	first.see("restore previous desk")
	first.typeIn("u")
	first.see("234.4 g")
	first.press(tea.KeyEnter)
	first.see("tue 7:00 pm")
}

func TestShortWindowKeepsContactAndExit(t *testing.T) {
	v := arrive(t)
	for _, size := range [][2]int{{43, 7}, {32, 6}, {42, 18}} {
		v.Resize(size[0], size[1])
		v.see("things i’ve made")
		v.see("get in touch")
		v.see("quit")
	}
	v.press(tea.KeyShiftTab)
	v.Resize(80, 24)
	v.press(tea.KeyEnter)
	v.see("andy@andymsun.com")
}

func TestTypingAfterClearingAPaste(t *testing.T) {
	v := arrive(t)
	v.Resize(22, 6)
	v.typeIn("1")
	v.typeIn("t")
	v.paste("maybe i am that one user.")
	v.see("pasted")
	v.press(tea.KeyCtrlU)
	v.typeIn("max")
	v.press(tea.KeyBackspace)
	v.typeIn("ybe i am that one user.")
	v.see("retry maybe")
	v.Resize(80, 24)
	v.see("practice “maybe”")
	v.press(tea.KeyEnter)
	v.typeIn("maybe")
	v.see("got it.")
	v.press(tea.KeyEsc)
	v.see("you used it too.")
}

func TestPasteRecipeFromNarrowReceipt(t *testing.T) {
	v := arrive(t)
	v.Resize(26, 11)
	v.paste("brew v1-21-3-93-3-63-29-  \r\n 359-5-107-158-209-303")
	v.press(tea.KeyEnter)
	v.see("take a sip")
	v.Resize(80, 24)
	v.press(tea.KeyEnter)
	v.see("brew v1-21-3-93-3-63-29-359-5-107-158-209-303")
	v.paste("brew v1-21-3-93-3-63-29-359-5\n/exit")
	v.see("invalid recipe")
}
