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

// A Form XObject is a graphics group, not a form widget. Unknown
// inventory kinds remain generic objects rather than inferred types.
func layerTypeIcon(kind string) string {
	switch kind {
	case "image":
		return "i-image_edit"
	case "form", "group", "object_group":
		return "i-group_objects"
	case "widget":
		return "i-nav_forms"
	case "text", "hidden_text":
		return "i-nav_text"
	default:
		return "i-nav_objects"
	}
}

// A branch can still be expanded without an editable canvas token.
// Widget object tokens may be negative; zero alone means unavailable.
func layerItemUnavailable(branch bool, object, text int) bool {
	return !branch && object == 0 && text == 0
}

// Compose a localized display-only tooltip. OCG states in the inventory are
// declared defaults, not computed per-occurrence visibility.
func layerRowTooltipText(label,defaultState string,ocg bool) string {
	if label=="" { return "" }
	if ocg && defaultState!="" { return label+"\r\n"+defaultState }
	return label
}

func layerCanvasSelected(object,text int,objects,texts map[int]bool) bool {
	return object!=0 && objects[object] || text!=0 && texts[text]
}

func layerChevronVisible(layout bookmarkRowLayout,minWidth int) bool {
	return layout.branchRight-layout.branchLeft>=minWidth
}

func layerChevronHit(layout bookmarkRowLayout,x,minWidth int) bool {
	return layerChevronVisible(layout,minWidth) && x>=layout.branchLeft && x<layout.branchRight
}

// A row's explanation describes only real capabilities. OCG status icons
// and hidden text markers are indicators, not visibility/lock commands.
type layerHelpKind uint8
const (
	layerHelpDefault layerHelpKind = iota
	layerHelpBranch
	layerHelpSelectableBranch
	layerHelpObject
	layerHelpUnavailable
	layerHelpOCG
	layerHelpHiddenText
	layerHelpHiddenTextUnavailable
)

func layerHelpForRow(ocg,branch,hiddenText,hasItem bool,object,text int) layerHelpKind {
	if ocg { return layerHelpOCG }
	if branch {
		if hasItem && object!=0 { return layerHelpSelectableBranch }
		return layerHelpBranch
	}
	if !hasItem { return layerHelpDefault }
	if hiddenText {
		if object!=0 || text!=0 { return layerHelpHiddenText }
		return layerHelpHiddenTextUnavailable
	}
	if object!=0 || text!=0 { return layerHelpObject }
	return layerHelpUnavailable
}

func layerHelpLayout(width,height,base,band,minList,minWidth int) (listTop int,shown bool) {
	shown=width>=minWidth && height>=base+band+minList
	if shown { return base+band,true }
	return base,false
}
