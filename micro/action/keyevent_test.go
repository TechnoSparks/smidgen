package action

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestKeyEventCarriesFullGrapheme(t *testing.T) {
	const grapheme = "👍🏽"
	ev := keyEvent(tcell.NewEventKey(tcell.KeyRune, grapheme, tcell.ModNone))
	if ev.str != grapheme {
		t.Errorf("keyEvent str = %q, want %q", ev.str, grapheme)
	}
	if ev.Name() != grapheme {
		t.Errorf("KeyEvent.Name() = %q, want %q", ev.Name(), grapheme)
	}
}

func TestKeyEventSingleRuneMatchesBinding(t *testing.T) {
	bound, ok := findSingleEvent("a")
	if !ok {
		t.Fatal("findSingleEvent(a) failed")
	}
	ev := keyEvent(tcell.NewEventKey(tcell.KeyRune, "a", tcell.ModNone))
	if !eventsEqual(bound, ev) {
		t.Errorf("binding event %#v does not equal input event %#v", bound, ev)
	}
}

func TestCtrlRuneKeyBindings(t *testing.T) {
	for name, want := range map[string]rune{
		"CtrlSpace":      ' ',
		"CtrlLeftSq":     '[',
		"CtrlBackslash":  '\\',
		"CtrlRightSq":    ']',
		"CtrlCarat":      '^',
		"CtrlUnderscore": '_',
	} {
		t.Run(name, func(t *testing.T) {
			bound, ok := findSingleEvent(name)
			if !ok {
				t.Fatalf("findSingleEvent(%q) failed", name)
			}
			ev := keyEvent(tcell.NewEventKey(tcell.KeyRune, string(want), tcell.ModCtrl))
			if !eventsEqual(bound, ev) {
				t.Errorf("binding %q (%#v) does not match event %#v", name, bound, ev)
			}
		})
	}
}
