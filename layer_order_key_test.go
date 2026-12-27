package main

import "testing"

func TestLayerOrderStep(t *testing.T) {
	for _, key := range []uintptr{0x21, 0x22, 0x20, 0x25} {
		for mods := 0; mods < 8; mods++ {
			want := 0
			if (key == 0x21 || key == 0x22) && (mods == 1 || mods == 2) {
				want = mods
				if key == 0x22 {
					want = -want
				}
			}
			if got := layerOrderStep(key, mods&1 != 0, mods&2 != 0, mods&4 != 0); got != want {
				t.Fatalf("key %x modifiers %d: got %d want %d", key, mods, got, want)
			}
		}
	}
}
