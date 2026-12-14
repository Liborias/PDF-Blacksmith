package main

import (
	"strconv"
	"strings"
)

const defaultProofTACLimit = 300

func parseProofTACLimit(input string) (*float64, bool) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, true
	}
	value := strings.TrimSpace(strings.TrimSuffix(input, "%"))
	if strings.IndexFunc(value, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.' && r != ','
	}) >= 0 {
		return nil, false
	}
	limit, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", "."), 64)
	if err != nil || limit > 400 {
		return nil, false
	}
	return &limit, true
}

func proofTACLimitMessage(input string, maximum *float64) uiMessage {
	limit, valid := parseProofTACLimit(input)
	if !valid {
		return uiProofTACInvalid
	}
	if limit == nil {
		return uiProofTACDisabled
	}
	if maximum == nil || !(*maximum >= 0 && *maximum <= 400) {
		return uiProofTACUnavailable
	}
	if *maximum > *limit {
		return uiProofTACExceeded
	}
	return uiProofTACWithin
}
