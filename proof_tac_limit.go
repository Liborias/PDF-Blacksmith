package main

import (
	"strconv"
	"strings"
)

const defaultProofTACLimit = 300

func proofTACLimitMessage(input string, maximum *float64) uiMessage {
	input = strings.TrimSpace(input)
	if input == "" {
		return uiProofTACDisabled
	}
	value := strings.TrimSpace(strings.TrimSuffix(input, "%"))
	if strings.IndexFunc(value, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.' && r != ','
	}) >= 0 {
		return uiProofTACInvalid
	}
	limit, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", "."), 64)
	if err != nil || limit > 400 {
		return uiProofTACInvalid
	}
	if maximum == nil || !(*maximum >= 0 && *maximum <= 400) {
		return uiProofTACUnavailable
	}
	if *maximum > limit {
		return uiProofTACExceeded
	}
	return uiProofTACWithin
}
