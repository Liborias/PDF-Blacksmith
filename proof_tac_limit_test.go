package main

import (
	"math"
	"testing"
)

func TestProofTACLimitMessage(t *testing.T) {
	value := func(number float64) *float64 { return &number }
	for _, sample := range []struct {
		name    string
		input   string
		maximum *float64
		want    uiMessage
	}{
		{"default threshold", "300", value(310), uiProofTACExceeded},
		{"current print box below the threshold", "300", value(100), uiProofTACWithin},
		{"exact threshold", "300", value(300), uiProofTACWithin},
		{"raw measurement compared before rounding", "300,39", value(766 * 100.0 / 255), uiProofTACExceeded},
		{"decimal and percent suffix", " 300,4 % ", value(766 * 100.0 / 255), uiProofTACWithin},
		{"dot decimal", "300.4", value(766 * 100.0 / 255), uiProofTACWithin},
		{"full process ink", "400", value(400), uiProofTACWithin},
		{"zero percent limit", "0", value(0), uiProofTACWithin},
		{"zero exceeds when any ink is present", "0", value(100.0 / 255), uiProofTACExceeded},
		{"turned off", " ", value(400), uiProofTACDisabled},
		{"waiting for the matching proof", "300", nil, uiProofTACUnavailable},
		{"non-finite measurement", "300", value(math.NaN()), uiProofTACUnavailable},
		{"invalid measurement above 400", "300", value(401), uiProofTACUnavailable},
		{"threshold above 400", "400.1", value(300), uiProofTACInvalid},
		{"negative threshold", "-1", value(300), uiProofTACInvalid},
		{"unrecognized suffix", "300foo", value(300), uiProofTACInvalid},
		{"mixed decimal separators", "30,0.2", value(300), uiProofTACInvalid},
		{"percent sign on its own", "%", value(300), uiProofTACInvalid},
		{"non-finite threshold", "NaN", value(300), uiProofTACInvalid},
	} {
		t.Run(sample.name, func(t *testing.T) {
			if got := proofTACLimitMessage(sample.input, sample.maximum); got != sample.want {
				t.Fatalf("TAC limit with %q returned %q, want %q", sample.input, got, sample.want)
			}
		})
	}
}
