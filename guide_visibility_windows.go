package main

const (
	idToggleLayoutGuides           = 19320
	uiShowGuides         uiMessage = "ui.zobrazit.voditka.a723507751"
	uiHideGuides         uiMessage = "win32.guides.hide"
)

func guideVisibilityCaption(v *documentView) uiMessage {
	if v != nil && v.ready() && !v.guides.hidden {
		return uiHideGuides
	}
	return uiShowGuides
}

func (a *app) syncGuideVisibilityButton() {
	if h := a.headerControl(idToggleLayoutGuides); h != 0 {
		label := a.uiText(guideVisibilityCaption(a.view))
		if getText(h) != label {
			setText(h, label)
			a.setTooltip(h, label)
			invalidate(h)
		}
	}
}

// Toggle only the document mask. Individual eyes, locks and the magnet's
// temporary drag overlay are independent of this preference.
func (a *app) toggleReaderGuides(v *documentView) {
	if v == nil || !v.ready() || a.busy || v.contentMove.pick.source != 0 {
		return
	}
	if a.guideGesture.view == v {
		a.cancelNativeGuide()
	}
	if a.guideContextStrip.session.view == v {
		a.hideGuideContextStrip(false)
	}
	v.guides.setAllGuidesHidden(!v.guides.hidden)
	if a.window != 0 {
		v.invalidateOverlay(v.viewport)
	}
	if v == a.view {
		a.syncGuideVisibilityButton()
		a.syncGuidePanel()
	}
	if a.comparisonVisible() {
		a.updateComparisonNavigation()
	}
}
