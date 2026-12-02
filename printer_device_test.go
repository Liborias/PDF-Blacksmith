package main

import (
	"errors"
	"testing"
	"unicode/utf16"
)

func TestDefaultPrinterNameUTF16AndGrowth(t *testing.T) {
	name := "Síťová tiskárna 🖨"
	units := append(utf16.Encode([]rune(name)), 0)
	calls := 0
	got, err := readDefaultPrinterName(func(buf []uint16) (uint32, error) {
		calls++
		if calls == 1 {
			if buf != nil { t.Fatal("initial query must use nil buffer") }
			return 2, errPrinterNameBuffer
		}
		if len(buf) < len(units) { return uint32(len(units)), errPrinterNameBuffer }
		copy(buf, units)
		return uint32(len(units)), nil
	})
	if err != nil || got != name || calls != 3 {
		t.Fatalf("name=%q err=%v calls=%d", got, err, calls)
	}
}

func TestDefaultPrinterNameErrors(t *testing.T) {
	other := errors.New("spooler unavailable")
	for _, tc := range []struct {
		name string
		query func([]uint16) (uint32, error)
		want error
	}{
		{"missing", func([]uint16) (uint32, error) { return 0, errNoDefaultPrinter }, errNoDefaultPrinter},
		{"spooler", func([]uint16) (uint32, error) { return 0, other }, other},
		{"oversize", func([]uint16) (uint32, error) { return maxPrinterNameUnits+1, errPrinterNameBuffer }, errInvalidPrinterName},
		{"zero", func([]uint16) (uint32, error) { return 0, errPrinterNameBuffer }, errInvalidPrinterName},
		{"no growth", func([]uint16) (uint32, error) { return 2, errPrinterNameBuffer }, errInvalidPrinterName},
		{"no terminator", func(buf []uint16) (uint32, error) {
			if buf == nil { return 2, errPrinterNameBuffer }
			buf[0], buf[1] = 'A', 'B'
			return 2, nil
		}, errInvalidPrinterName},
		{"empty", func(buf []uint16) (uint32, error) {
			if buf == nil { return 2, errPrinterNameBuffer }
			return 1, nil
		}, errInvalidPrinterName},
		{"disappeared", func(buf []uint16) (uint32, error) {
			if buf == nil { return 2, errPrinterNameBuffer }
			return 0, errNoDefaultPrinter
		}, errNoDefaultPrinter},
		{"retry limit", func(buf []uint16) (uint32, error) {
			return uint32(len(buf)+2), errPrinterNameBuffer
		}, errPrinterNameBuffer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readDefaultPrinterName(tc.query)
			if got != "" || !errors.Is(err, tc.want) { t.Fatalf("got %q, %v; want %v", got, err, tc.want) }
		})
	}
}
