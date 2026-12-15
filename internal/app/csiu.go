package app

import (
	"reflect"
	"strconv"
	"strings"
)

// Actions that a terminal can ask for with a "CSI u" key sequence.
const (
	csiUndo = "undo"
	csiRedo = "redo"
	csiCopy = "copy"
)

// csiAction decodes the key sequences that Bubble Tea does not know. Terminals
// with the kitty keyboard protocol (kitty, WezTerm, Ghostty, iTerm2...) send
// ctrl+shift+z as "ESC [ 122 ; 6 u", which arrives as an unknown-sequence
// message. Here the ones that matter are turned into actions: ctrl+shift+z
// undoes, ctrl+shift+c and ctrl+shift+y copy (the first one is often kept by
// the terminal for its own copy, the second is free).
func csiAction(msg any) (string, bool) {
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem().Kind() != reflect.Uint8 ||
		v.Type().Name() != "unknownCSISequenceMsg" {
		return "", false
	}
	seq := strings.TrimPrefix(string(v.Bytes()), "\x1b[")
	return parseCSIu(seq)
}

// parseCSIu reads a "code;modifiers u" sequence (without the introducer) and
// returns the action bound to that key, if any.
func parseCSIu(seq string) (string, bool) {
	if a, ok := parseCSISuper(seq); ok {
		return a, true
	}
	if !strings.HasSuffix(seq, "u") {
		return "", false
	}
	parts := strings.Split(strings.TrimSuffix(seq, "u"), ";")
	if len(parts) != 2 {
		return "", false
	}
	code, err := strconv.Atoi(strings.Split(parts[0], ":")[0])
	if err != nil {
		return "", false
	}
	mod, err := strconv.Atoi(strings.Split(parts[1], ":")[0])
	if err != nil || mod < 1 {
		return "", false
	}
	// The modifiers are sent as 1 + a bit mask: shift 1, alt 2, ctrl 4.
	bits := mod - 1
	shift, alt, ctrl := bits&1 != 0, bits&2 != 0, bits&4 != 0
	if !ctrl || alt {
		return "", false
	}
	if !shift {
		return "", false
	}
	switch code {
	case 'z', 'Z':
		return csiUndo, true
	case 'c', 'C', 'y', 'Y':
		return csiCopy, true
	}
	return "", false
}

// Actions of the keys that carry the super (cmd) modifier, named
// "nav:<unit>:<back|fwd>:<move|select>" or "del:<unit>:<back|fwd>".
const (
	csiNavPrefix = "nav:"
	csiDelPrefix = "del:"
)

// parseCSISuper reads the key sequences of cmd+arrows, cmd+backspace and
// cmd+delete, which terminals send when they report the super key (the
// modifier bit 8): "1;9D" (cmd+left), "1;10C" (shift+cmd+right), "3;9~"
// (cmd+delete) and "127;9u" (cmd+backspace). Kitty sends them when the key is
// mapped to the sequence (see the README); other terminals may too.
func parseCSISuper(seq string) (string, bool) {
	if len(seq) < 3 {
		return "", false
	}
	final := seq[len(seq)-1]
	parts := strings.Split(seq[:len(seq)-1], ";")
	if len(parts) != 2 {
		return "", false
	}
	code, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", false
	}
	mod, err := strconv.Atoi(strings.Split(parts[1], ":")[0])
	if err != nil || mod < 1 {
		return "", false
	}
	bits := mod - 1
	shift, alt, ctrl, super := bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0
	if !super || alt || ctrl {
		return "", false
	}
	sel := "move"
	if shift {
		sel = "select"
	}
	nav := func(unit, dir string) (string, bool) {
		return csiNavPrefix + unit + ":" + dir + ":" + sel, true
	}
	switch {
	case final == 'D' && code == 1:
		return nav("line", "back")
	case final == 'C' && code == 1:
		return nav("line", "fwd")
	case final == 'A' && code == 1, final == 'H' && code == 1:
		return nav("doc", "back")
	case final == 'B' && code == 1, final == 'F' && code == 1:
		return nav("doc", "fwd")
	case final == '~' && code == 3 && !shift:
		return csiDelPrefix + "line:fwd", true
	case final == 'u' && code == 127 && !shift:
		return csiDelPrefix + "line:back", true
	}
	return "", false
}
