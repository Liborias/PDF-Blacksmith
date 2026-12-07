package main

import (
	"slices"
	"testing"
)

func TestParseSplitNames(t *testing.T) {
	for _, test := range []struct {
		input, separator string
		want             []string
		ok               bool
	}{
		{"  \r\n \n", ";", nil, true},
		{" Září 2026\r\n\r\n Číslo, příloha\rTitul.PDF \n", "", []string{"Září 2026", "Číslo, příloha", "Titul.PDF"}, true},
		{"Začátek; Konec\r\n Příloha;Dodatek ", ";", []string{"Začátek", "Konec", "Příloha", "Dodatek"}, true},
		{" První  || Druhá", "||", []string{"První", "Druhá"}, true},
		{"A\tB", "\t", []string{"A", "B"}, true},
		{"A;;C", ";", nil, false},
		{"A;B; ", ";", nil, false},
	} {
		got, ok := parseSplitNames(test.input, test.separator)
		if ok != test.ok || !slices.Equal(got, test.want) {
			t.Errorf("parseSplitNames(%q, %q) = %q, %t; want %q, %t", test.input, test.separator, got, ok, test.want, test.ok)
		}
	}
}
