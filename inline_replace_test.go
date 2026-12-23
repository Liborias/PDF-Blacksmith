package main

import "testing"

func TestInlineTypedReplacement(t *testing.T) {
	for _, ch := range []uintptr{'A', 'ř', ' ', '€', '中'} {
		if !inlineTypedReplacement(ch, 0, 3) || inlineTypedReplacement(ch, 2, 2) {
			t.Errorf("unexpected replacement for %U", ch)
		}
	}
	for _, ch := range []uintptr{8, 9, 13, 22, 26, 27, 127, 0xd800, 0xdfff, 0x10000} {
		if inlineTypedReplacement(ch, 1, 4) {
			t.Errorf("should leave %U to RichEdit", ch)
		}
	}
}
