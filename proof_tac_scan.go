package main

import (
	"fmt"
	"strconv"
	"strings"
)

type proofTACPage struct {
	Page    int     `json:"page"`
	Maximum float64 `json:"maximum_tac"`
}

type proofTACCheck struct {
	Limit     float64        `json:"limit"`
	OverLimit []proofTACPage `json:"over_limit"`
}

func (locale uiLocale) proofPercent(value float64, digits int) string {
	number := strconv.FormatFloat(value, 'f', digits, 64)
	if locale == uiCzech {
		number = strings.Replace(number, ".", ",", 1)
	}
	return number + " %"
}

func (check proofTACCheck) reportLines(locale uiLocale, order []int, checked int) []string {
	limit := locale.proofPercent(check.Limit, -1)
	if len(check.OverLimit) == 0 {
		return []string{fmt.Sprintf(locale.text(uiProofTACScanWithin), limit)}
	}
	byPage := make(map[int]float64, len(check.OverLimit))
	for _, page := range check.OverLimit {
		byPage[page.Page] = page.Maximum
	}
	lines := []string{fmt.Sprintf(locale.text(uiProofTACScanExceeded), limit, len(check.OverLimit), checked)}
	for position, page := range order {
		if maximum, found := byPage[page]; found {
			lines = append(lines, fmt.Sprintf(locale.text(uiProofTACScanPage), position+1, locale.proofPercent(maximum, 2)))
		}
	}
	return lines
}
