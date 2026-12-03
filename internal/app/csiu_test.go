package app

import "testing"

// TestParseCSIu checks the decoding of the "CSI u" sequences that terminals
// send for ctrl+shift combinations.
func TestParseCSIu(t *testing.T) {
	cases := []struct {
		seq    string
		action string
		ok     bool
	}{
		{"122;6u", csiUndo, true}, // ctrl+shift+z, as seen in a keys.log
		{"121;6u", csiCopy, true}, // ctrl+shift+y
		{"99;6u", csiCopy, true},  // ctrl+shift+c
		{"122;5u", "", false},     // ctrl+z alone is not bound
		{"99;5u", "", false},      // plain ctrl+c is a normal key (quit)
		{"122;2u", "", false},     // shift+z only
		{"122;7u", "", false},     // ctrl+alt+z
		{"122u", "", false},
		{"x;6u", "", false},
		{"122;6~", "", false},
	}
	for _, tc := range cases {
		got, ok := parseCSIu(tc.seq)
		if got != tc.action || ok != tc.ok {
			t.Errorf("parseCSIu(%q) = %q, %v; want %q, %v", tc.seq, got, ok, tc.action, tc.ok)
		}
	}
}

func TestParseCSISuper(t *testing.T) {
	for seq, want := range map[string]string{
		"1;9D":   "nav:line:back:move",
		"1;10D":  "nav:line:back:select",
		"1;9C":   "nav:line:fwd:move",
		"1;10C":  "nav:line:fwd:select",
		"1;9A":   "nav:doc:back:move",
		"1;10B":  "nav:doc:fwd:select",
		"3;9~":   "del:line:fwd",
		"127;9u": "del:line:back",
	} {
		got, ok := parseCSIu(seq)
		if !ok || got != want {
			t.Errorf("parseCSIu(%q) = %q, %v; want %q", seq, got, ok, want)
		}
	}
	for _, seq := range []string{"1;5D", "1;3D", "1;13D", "3;10~", "127;10u", "2;9~", "1;1D"} {
		if got, ok := parseCSIu(seq); ok {
			t.Errorf("parseCSIu(%q) = %q, want no action", seq, got)
		}
	}
}
