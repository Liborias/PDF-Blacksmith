package main

import (
	"errors"
	"unicode/utf16"
)

var (
	errNoDefaultPrinter = errors.New("no default printer")
	errPrinterNameBuffer = errors.New("printer name buffer too small")
	errInvalidPrinterName = errors.New("invalid printer name returned by driver")
)

const maxPrinterNameUnits = 32768

// A query returns the required/written UTF-16 unit count including NUL.
// Retry only bounded growth: the Windows default can change between calls.
func readDefaultPrinterName(query func([]uint16) (uint32, error)) (string, error) {
	size, err := query(nil)
	if !errors.Is(err, errPrinterNameBuffer) {
		if err != nil { return "", err }
		return "", errInvalidPrinterName
	}
	for attempt := 0; attempt < 4; attempt++ {
		if size < 2 || size > maxPrinterNameUnits {
			return "", errInvalidPrinterName
		}
		buffer := make([]uint16, int(size))
		written, err := query(buffer)
		if errors.Is(err, errPrinterNameBuffer) {
			if written <= size { return "", errInvalidPrinterName }
			size = written
			continue
		}
		if err != nil { return "", err }
		if written < 2 || written > uint32(len(buffer)) || buffer[written-1] != 0 {
			return "", errInvalidPrinterName
		}
		for _, unit := range buffer[:written-1] {
			if unit == 0 { return "", errInvalidPrinterName }
		}
		return string(utf16.Decode(buffer[:written-1])), nil
	}
	return "", errPrinterNameBuffer
}
