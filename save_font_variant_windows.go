package main

const idSaveVariant = 19428

func (p *saveAsPanel) extended(a *app) bool {
	c := a.choices[p.variant]
	return c != nil && c.index == 1 && p.colors.mode.key() == ""
}

func (p *saveAsPanel) refreshVariant(a *app, converting bool) {
	key := uiMessage("win32.Variant.StandardHelp")
	if converting {
		a.choices[p.variant].selectIndex(0)
		key = "win32.Variant.Conversion"
	} else if p.extended(a) {
		key = "win32.Variant.ExtendedHelp"
	}
	hint := a.uiText(key)
	if getText(p.variantHint) != hint { setText(p.variantHint, hint) }
	a.setTooltip(p.variant, hint)
	setEnabled(p.variant, !a.busy && !converting)
}

// Only page-local indices cross the PDF boundary. Session IDs, history,
// selection state and file locations never enter the saved representation.
type guidePageData struct {
	Version int
	Locked, Hidden bool
	Groups []savedGuideGroup
	Lines []savedGuideLine
}
type savedGuideGroup struct {
	Name string
	Locked, Hidden, Collapsed bool
}
type savedGuideLine struct {
	Axis layoutGuideAxis
	Coordinate float64
	RGB [3]uint8
	Group int
	Locked, Hidden bool
}

func (v *documentView) guideSnapshot() *map[int]guidePageData {
	s := &v.guides
	pages := make(map[int]guidePageData)
	groupIDs := make(map[layoutGuideGroupID]int)
	for _, g := range s.groups {
		p := pages[g.Source]
		p.Groups = append(p.Groups,savedGuideGroup{g.Name,g.Locked,g.Hidden,g.Collapsed})
		groupIDs[g.ID] = len(p.Groups)
		pages[g.Source] = p
	}
	for _, g := range s.guides {
		p := pages[g.Source]
		p.Lines = append(p.Lines,savedGuideLine{g.Axis,g.Coordinate,[3]uint8{g.Color.R,g.Color.G,g.Color.B},groupIDs[g.Group],g.Locked,g.Hidden})
		pages[g.Source] = p
	}
	for n,p := range pages {
		p.Version,p.Locked,p.Hidden = 1,s.locked,s.hidden
		pages[n] = p
	}
	return &pages
}

func restoredGuideData(pages map[int]guidePageData, count int) layoutGuideState {
	var s layoutGuideState
	s.init()
	for n:=1; n<=count; n++ {
		p,ok := pages[n]
		if !ok || p.Version!=1 { continue }
		if len(s.guides)==0 { s.locked,s.hidden = p.Locked,p.Hidden }
		base := s.nextGroup
		for _, g := range p.Groups {
			s.nextGroup++
			s.groups=append(s.groups,layoutGuideGroup{ID:s.nextGroup,Source:n,Name:g.Name,Locked:g.Locked,Hidden:g.Hidden,Collapsed:g.Collapsed})
		}
		for _, l := range p.Lines {
			if l.Group<0 || l.Group>len(p.Groups) || l.Axis>guidePDFY || !rulerFinite(l.Coordinate) { continue }
			var group layoutGuideGroupID
			if l.Group>0 { group=base+layoutGuideGroupID(l.Group) }
			s.nextID++
			s.guides=append(s.guides,layoutGuide{ID:s.nextID,Source:n,Axis:l.Axis,Coordinate:l.Coordinate,
				Color:layoutGuideColor{l.RGB[0],l.RGB[1],l.RGB[2]},Group:group,Locked:l.Locked,Hidden:l.Hidden})
		}
	}
	return s
}
