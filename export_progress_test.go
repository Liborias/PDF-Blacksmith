package main

import (
	"slices"
	"strings"
	"testing"
)

func TestExportProgressFragmentsAndDiagnosticLines(t *testing.T) {
	var events []exportProgressEvent
	writer := exportProgressWriter{report: func(event exportProgressEvent) { events = append(events, event) }}
	chunks := []string{
		"diagnostic\r\nexport-prog",
		"ress {\"stage\":\"convert\",\"done\":2,",
		"\"total\":12}\r\n" + strings.Repeat("x", 1000),
		"export-progress {\"stage\":\"raster\"}\nexport-progress {\"stage\":\"verify\",\"done\":15,\"total\":12}\n",
		"export-progress {\"stage\":\"save\"}\n",
	}
	for _, chunk := range chunks {
		if count, err := writer.Write([]byte(chunk)); err != nil || count != len(chunk) {
			t.Fatalf("Write reported %d, %v for a %d-byte chunk", count, err, len(chunk))
		}
	}
	if got := strings.TrimSpace(string(writer.diagnostics)); got != "diagnostic" {
		t.Errorf("stderr diagnostics = %q", got)
	}
	want := []exportProgressEvent{{Stage: "convert", Done: 2, Total: 12}, {Stage: "save"}}
	if !slices.Equal(events, want) {
		t.Errorf("progress events = %v, want %v", events, want)
	}
}
