package editor

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// List continuation: enter at the end of a list item starts the next item.

var (
	contCheckRe   = regexp.MustCompile(`^(\s*)- \[[ xX]\]\s?`)
	contBulletRe  = regexp.MustCompile(`^(\s*)([-*+])\s+`)
	contOrderedRe = regexp.MustCompile(`^(\s*)(\d+)\.\s+`)
)

// listContinuation recognises a list item (bullet, numbered or checkbox) and
// returns the length in runes of its marker and the marker of the next item:
// the same bullet, the next number, an unchecked box.
func listContinuation(line string) (plen int, next string, ok bool) {
	if m := contCheckRe.FindStringSubmatch(line); m != nil {
		return utf8.RuneCountInString(m[0]), m[1] + "- [ ] ", true
	}
	if m := contBulletRe.FindStringSubmatch(line); m != nil {
		return utf8.RuneCountInString(m[0]), m[1] + m[2] + " ", true
	}
	if m := contOrderedRe.FindStringSubmatch(line); m != nil {
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return 0, "", false
		}
		return utf8.RuneCountInString(m[0]), m[1] + strconv.Itoa(n+1) + ". ", true
	}
	return 0, "", false
}

// inFence reports whether line idx is inside a fenced code block, where
// nothing is continued.
func (e Editor) inFence(idx int) bool {
	in := false
	for i := 0; i < idx && i < len(e.lines); i++ {
		t := strings.TrimSpace(e.lines[i])
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			in = !in
		}
	}
	return in
}

// newlineContinue is enter: a new line, which starts with the next marker when
// the cursor is after the marker of a list item. Enter on an empty item ends
// the list instead, leaving an empty line.
func (e *Editor) newlineContinue() {
	if e.selecting {
		e.deleteSelection()
	}
	e.clampCol()
	if e.inFence(e.cursorLine) {
		e.newline()
		return
	}
	line := e.currentLine()
	plen, next, ok := listContinuation(line)
	if !ok || e.cursorCol < plen {
		e.newline()
		return
	}
	if e.cursorCol == runeLen(line) && strings.TrimSpace(string([]rune(line)[plen:])) == "" {
		e.lines[e.cursorLine] = ""
		e.cursorCol = 0
		e.Dirty = true
		e.ensureCursorVisible()
		return
	}
	e.newline()
	rest := strings.TrimLeft(e.lines[e.cursorLine], " \t")
	e.lines[e.cursorLine] = next + rest
	e.cursorCol = runeLen(next)
	e.ensureCursorVisible()
}
