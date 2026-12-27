package main

import "testing"

func TestInlineMagnetToolbarClick(t *testing.T) {
	a := &app{view: &documentView{}, activeTab: &documentTab{}}
	a.view.order = []int{1}
	if !a.clickMagnetIcon() || a.activeTab.snap.enabled || a.activeTab.snap.hasTargets() {
		t.Fatal("empty picker")
	}
	// Exercise every nonempty subset, including grid + guides only.
	for mask := 1; mask < 1<<(len(magnetKeys)-1); mask++ {
		a.activeTab.snap = snapOptions{}
		for bit := 0; bit < len(magnetKeys)-1; bit++ {
			if mask&(1<<bit) != 0 {
				a.magnetCommand(idMagnetGrid + bit)
			}
		}
		saved := a.activeTab.snap
		if !saved.enabled || a.clickMagnetIcon() || a.activeTab.snap.enabled {
			t.Fatal("pause", mask)
		}
		if !a.clickMagnetIcon() || a.activeTab.snap != saved {
			t.Fatal("resume", mask)
		}
	}
	a.busy = true
	if a.clickMagnetIcon() || !a.activeTab.snap.enabled {
		t.Fatal("busy")
	}
}

func TestInlineGuideVisibilityToolbar(t *testing.T) {
	a := &app{view: &documentView{}, activeTab: &documentTab{snap: snapOptions{enabled: true}}}
	v := a.view
	v.order = []int{1}
	other := &documentView{secondary: true}
	other.order = []int{1}
	v.guides.add(1, guidePDFX, 10)
	v.guides.add(1, guidePDFY, 20)
	v.guides.guides[1].Hidden = true
	v.guides.guides[0].Locked = true
	original := a.activeTab.snap
	a.toggleReaderGuides(v)
	if !v.guides.hidden || other.guides.hidden || guideVisibilityCaption(v) != uiShowGuides {
		t.Fatal("hide")
	}
	a.toggleReaderGuides(other)
	a.toggleReaderGuides(v)
	if v.guides.hidden || !other.guides.hidden || !v.guides.visible(v.guides.guides[0]) || !v.guides.guides[0].Locked || v.guides.visible(v.guides.guides[1]) || original != a.activeTab.snap {
		t.Fatal("visibility isolation")
	}
	key, symbol, active := comparisonLocalVisual(v, idToggleLayoutGuides)
	if key != uiHideGuides || symbol != "i-toggle_guides" || !active || uiCzech.text(key) != "Skrýt vodítka" || uiEnglish.text(uiShowGuides) != "Show guides" {
		t.Fatal("presentation", key, symbol)
	}
	n := 0
	for _, b := range headerButtons {
		if b.id == idToggleLayoutGuides && b.symbol == symbol && headerToolbarGroup(b.id) == headerToolbarGroup(idMagnet) {
			n++
		}
	}
	if n != 1 || len(comparisonLocalActions) != 11 {
		t.Fatal("toolbar")
	}
}
