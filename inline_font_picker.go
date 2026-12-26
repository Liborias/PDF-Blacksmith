package main

import (
	"slices"
	"strings"
)

// Embedded faces can have the same display name but different PDF keys.
type fontIdentity struct{ key, label string }

func rememberFont(history []fontIdentity, face fontIdentity) []fontIdentity {
	history = slices.DeleteFunc(history, func(f fontIdentity) bool { return f == face })
	return append([]fontIdentity{face}, history[:min(4, len(history))]...)
}

// Return original combo indices, never positions in the filtered list.
func fontMatches(faces, history []fontIdentity, query string) (recent, matches []int) {
	q := strings.ToLower(strings.TrimSpace(query))
	for i, f := range faces {
		if strings.Contains(strings.ToLower(f.label), q) {
			matches = append(matches, i)
		}
	}
	if q == "" {
		for _, f := range history {
			if i := slices.Index(faces, f); i >= 0 {
				recent = append(recent, i)
			}
		}
	}
	return
}
