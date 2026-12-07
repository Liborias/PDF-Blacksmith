package main

import "strings"

// Blank lines are ignored. Empty entries within a delimited line are an
// error so an accidental repeated delimiter cannot shift the page mapping.
func parseSplitNames(input, separator string) ([]string, bool) {
	var names []string
	input = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(input)
	for line := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if separator == "" {
			names = append(names, strings.TrimSpace(line))
			continue
		}
		for item := range strings.SplitSeq(line, separator) {
			name := strings.TrimSpace(item)
			if name == "" {
				return nil, false
			}
			names = append(names, name)
		}
	}
	return names, true
}
