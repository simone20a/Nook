package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func enterAt(lines []string, line, col int) Editor {
	return press(New(lines, 30, 9).SetCursor(line, col), tea.KeyMsg{Type: tea.KeyEnter})
}

func TestListContinuation(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		line  int
		col   int
		want  string
		row   int
		col1  int
	}{
		{"bullet", []string{"- one"}, 0, 5, "- one|- ", 2, 3},
		{"star bullet indented", []string{"  * one"}, 0, 7, "  * one|  * ", 2, 5},
		{"numbered", []string{"1. one"}, 0, 6, "1. one|2. ", 2, 4},
		{"numbered 9", []string{"9. nine"}, 0, 7, "9. nine|10. ", 2, 5},
		{"checkbox done", []string{"- [x] done"}, 0, 10, "- [x] done|- [ ] ", 2, 7},
		{"empty item ends the list", []string{"- one", "- "}, 1, 2, "- one|", 2, 1},
		{"empty number ends the list", []string{"1. "}, 0, 3, "", 1, 1},
		{"split the item", []string{"- onetwo"}, 0, 5, "- one|- two", 2, 3},
		{"cursor in the marker: plain newline", []string{"- one"}, 0, 1, "-| one", 2, 1},
		{"plain text", []string{"hello"}, 0, 5, "hello|", 2, 1},
		{"rule is not a list", []string{"---"}, 0, 3, "---|", 2, 1},
		{"bold is not a list", []string{"**x**"}, 0, 5, "**x**|", 2, 1},
		{"inside a fence", []string{"```", "- code"}, 1, 6, "```|- code|", 3, 1},
	}
	for _, c := range cases {
		e := enterAt(c.lines, c.line, c.col)
		if got := strings.Join(e.Lines(), "|"); got != c.want {
			t.Errorf("%s: lines %q, want %q", c.name, got, c.want)
		}
		if e.CursorRow() != c.row || e.CursorCol1() != c.col1 {
			t.Errorf("%s: cursor %d:%d, want %d:%d", c.name, e.CursorRow(), e.CursorCol1(), c.row, c.col1)
		}
	}
}

func TestListContinuationUndoAndVimInsert(t *testing.T) {
	e := enterAt([]string{"- one"}, 0, 5)
	e = e.Undo()
	if got := strings.Join(e.Lines(), "|"); got != "- one" {
		t.Fatalf("undo: %q", got)
	}
	v := New([]string{"1. a"}, 30, 9).WithVim().SetCursor(0, 0)
	v = press(v, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")}, tea.KeyMsg{Type: tea.KeyEnter})
	if got := strings.Join(v.Lines(), "|"); got != "1. a|2. " {
		t.Fatalf("vim insert: %q", got)
	}
}

func TestPasteDoesNotContinue(t *testing.T) {
	e := New([]string{"- a"}, 30, 9)
	e = press(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x\ny"), Paste: true})
	if got := strings.Join(e.Lines(), "|"); got != "- ax|y" {
		t.Fatalf("paste: %q", got)
	}
}
