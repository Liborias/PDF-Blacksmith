package main

// Return the explanation index, independent of platform handles. Hover
// wins temporarily; after leaving, the checked mode wins over old focus.
type propertyIconHelpState struct {
	hovered, active, focused, enabled bool
}

func propertyIconHelpChoice(states []propertyIconHelpState) int {
	for i,s:=range states { if s.hovered && s.enabled { return i } }
	for i,s:=range states { if s.active { return i } }
	for i,s:=range states { if s.focused && s.enabled { return i } }
	return -1
}
