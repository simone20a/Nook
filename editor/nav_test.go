package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/simone20a/Nook/markdown"
)

func at(e Editor) (int, int) { return e.CursorRow(), e.CursorCol1() }

func doc() Editor {
	return New([]string{"foo bar", "", "baz qux"}, 30, 9).SetCursor(0, 4) // before "bar"
}

func TestLineStartEndCross(t *testing.T) {
	e := press(doc(), tea.KeyMsg{Type: tea.KeyHome})
	if r, c := at(e); r != 1 || c != 1 {
		t.Fatalf("home -> %d:%d, want 1:1", r, c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyHome}) // at the start: end of the previous line (none)
	if r, c := at(e); r != 1 || c != 1 {
		t.Fatalf("home at the doc start -> %d:%d", r, c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyEnd})
	e = press(e, tea.KeyMsg{Type: tea.KeyEnd}) // at the end: start of the next line
	if r, c := at(e); r != 2 || c != 1 {
		t.Fatalf("second end -> %d:%d, want 2:1", r, c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyLeft}) // back to line 1 end
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlA})
	if r, c := at(e); r != 1 || c != 1 {
		t.Fatalf("ctrl+a -> %d:%d, want 1:1", r, c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlE})
	if r, c := at(e); r != 1 || c != 8 {
		t.Fatalf("ctrl+e -> %d:%d, want 1:8", r, c)
	}
}

func TestWordSelectionCrossesLines(t *testing.T) {
	e := New([]string{"foo", "bar baz"}, 30, 9).SetCursor(1, 0)
	e = press(e, tea.KeyMsg{Type: tea.KeyShiftLeft, Alt: true}) // alt+shift+left
	if !e.selecting {
		t.Fatal("no selection")
	}
	if r, c := at(e); r != 1 || c != 1 {
		t.Fatalf("cursor %d:%d, want 1:1", r, c)
	}
	// The selection runs from the start of "foo" to the start of line 2, line
	// break included: typing replaces it.
	e = press(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("X")})
	if got := strings.Join(e.Lines(), "|"); got != "Xbar baz" {
		t.Fatalf("lines after typing over the selection: %q", got)
	}
}

func TestWordDeleteJoinsLines(t *testing.T) {
	e := New([]string{"foo", "bar"}, 30, 9).SetCursor(1, 0)
	e = press(e, tea.KeyMsg{Type: tea.KeyBackspace, Alt: true})
	if got := strings.Join(e.Lines(), "|"); got != "foobar" {
		t.Fatalf("alt+backspace at line start: %q", got)
	}
	e = New([]string{"foo bar", "baz"}, 30, 9).SetCursor(0, 4)
	e = press(e, tea.KeyMsg{Type: tea.KeyDelete, Alt: true})
	if got := strings.Join(e.Lines(), "|"); got != "foo |baz" {
		t.Fatalf("alt+delete: %q", got)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyDelete, Alt: true}) // at the end of the line: join
	if got := strings.Join(e.Lines(), "|"); got != "foo baz" {
		t.Fatalf("alt+delete at line end: %q", got)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlW})
	if got := strings.Join(e.Lines(), "|"); got != "baz" {
		t.Fatalf("ctrl+w: %q", got)
	}
}

func TestLineDeleteCrossesAndUndo(t *testing.T) {
	e := New([]string{"foo", "bar"}, 30, 9).SetCursor(1, 0)
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlU}) // at the start: join
	if got := strings.Join(e.Lines(), "|"); got != "foobar" {
		t.Fatalf("ctrl+u at start: %q", got)
	}
	e = e.DeleteBy(UnitLine, false)
	if got := strings.Join(e.Lines(), "|"); got != "bar" {
		t.Fatalf("DeleteBy line back: %q", got)
	}
	e = e.Undo()
	if got := strings.Join(e.Lines(), "|"); got != "foobar" {
		t.Fatalf("undo: %q", got)
	}
}

func TestNavigateAndVimReading(t *testing.T) {
	e := New([]string{"abc def", "x"}, 30, 9).SetCursor(0, 5)
	e = e.Navigate(UnitLine, false, true) // select to the line start
	if !e.selecting || e.cursorCol != 0 {
		t.Fatalf("select to line start: sel=%v col=%d", e.selecting, e.cursorCol)
	}
	e = e.Navigate(UnitDoc, true, false)
	if r, c := at(e); r != 2 || c != 2 {
		t.Fatalf("doc end %d:%d", r, c)
	}
	v := New([]string{"abc", "d"}, 30, 9).WithVim().SetCursor(0, 0)
	if v = v.Navigate(UnitDoc, true, false); v.cursorLine != 0 {
		t.Fatal("moved in vim mode")
	}
	r := New([]string{"abc"}, 30, 9).WithReading(true).DeleteBy(UnitLine, true)
	if r.Lines()[0] != "abc" {
		t.Fatal("deleted in reading mode")
	}
}

func TestAltBFAndWindowsAliases(t *testing.T) {
	e := New([]string{"foo bar"}, 30, 9)
	e = press(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b"), Alt: true})
	if _, c := at(e); c != 5 {
		t.Fatalf("alt+b col %d", c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f"), Alt: true})
	if _, c := at(e); c != 8 {
		t.Fatalf("alt+f col %d", c)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlH})
	if got := e.Lines()[0]; got != "foo " {
		t.Fatalf("ctrl+h: %q", got)
	}
	e = press(e, tea.KeyMsg{Type: tea.KeyCtrlShiftHome})
	if !e.selecting || e.cursorCol != 0 {
		t.Fatal("ctrl+shift+home should select to the doc start")
	}
}

// The Focus Line draws the text after a gutter as wide as the markdown prefix:
// the cursor has to stay inside the editor whatever the prefix.
func TestCursorStaysInViewWithPrefix(t *testing.T) {
	long := strings.Repeat("a", 60)
	for _, prefix := range []string{"", "- ", "# ", "### ", "1. ", "10. ", "- [ ] ", "> ", "  - "} {
		e := New([]string{prefix + long}, 20, 5)
		for _, step := range []string{"end", "left", "left", "right", "home", "end"} {
			e = press(e, tea.KeyMsg{Type: map[string]tea.KeyType{"end": tea.KeyEnd, "left": tea.KeyLeft, "right": tea.KeyRight, "home": tea.KeyHome}[step]})
			pos := markdown.PrefixWidth(e.LineAt(e.cursorLine)) + e.cursorCol - e.hScroll
			if pos < 0 || pos >= e.width {
				t.Fatalf("prefix %q after %s: cursor drawn at cell %d of %d", prefix, step, pos, e.width)
			}
		}
	}
}
