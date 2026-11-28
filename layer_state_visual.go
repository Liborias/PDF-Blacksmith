package main

// These are read-only indicators of the inventory, never command IDs.
func layerStateIcons(state string,locked bool) []string {
	var icons []string
	switch state {
	case "on": icons=append(icons,"i-guide_eye")
	case "off": icons=append(icons,"i-guide_eye_off")
	}
	if locked { icons=append(icons,"i-guide_lock") }
	return icons
}
