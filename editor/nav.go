package editor

// Units of the combined movement and deletion commands, which the screen
// asks for when the terminal sends them as escape sequences that Bubble Tea
// has no key for (cmd+arrows with a terminal that reports the super key).
const (
	UnitWord = "word" // alt+arrows
	UnitLine = "line" // cmd+left/right
	UnitDoc  = "doc"  // cmd+up/down
)

// Navigate moves the cursor by a unit, forward (right, down) or back (left,
// up), extending the selection when extend is true. At the edge of a line a
// word or line movement goes on in the neighbouring line. It does nothing in
// vim and reading modes.
func (e Editor) Navigate(unit string, forward, extend bool) Editor {
	if e.reading || e.vim {
		return e
	}
	var move func(Editor) Editor
	switch {
	case unit == UnitWord && forward:
		move = Editor.moveWordRight
	case unit == UnitWord:
		move = Editor.moveWordLeft
	case unit == UnitLine && forward:
		move = Editor.moveEnd
	case unit == UnitLine:
		move = Editor.moveHome
	case unit == UnitDoc && forward:
		move = Editor.moveDocEnd
	case unit == UnitDoc:
		move = Editor.moveDocStart
	default:
		return e
	}
	e.unfreeze()
	if extend {
		return withSelection(e, move)
	}
	return move(e)
}

// DeleteBy deletes by a unit (UnitWord or UnitLine), forward or back, as one
// step of the undo history. A selection is deleted instead. At the edge of a
// line the neighbouring line is joined. It does nothing in vim and reading modes.
func (e Editor) DeleteBy(unit string, forward bool) Editor {
	if e.reading || e.vim {
		return e
	}
	before := e.snapshot()
	e.unfreeze()
	switch {
	case unit == UnitWord && forward:
		e.deleteWordForward()
	case unit == UnitWord:
		e.deleteWordBack()
	case unit == UnitLine && forward:
		e.deleteToLineEnd()
	case unit == UnitLine:
		e.deleteToLineStart()
	default:
		return e
	}
	return e.commit(before, "")
}
