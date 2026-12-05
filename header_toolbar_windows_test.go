package main

import "testing"

// No native window is needed to verify the real toolbar and reader state.
func TestHeaderToolbarRulerAction(t *testing.T) {
	index := -1
	for i, button := range headerButtons {
		if button.id == idToggleLayoutRulers {
			if index != -1 {
				t.Fatal("duplicate ruler button")
			}
			index = i
		}
	}
	if index < 1 || headerButtons[index-1].id != idToggleLayoutGrid ||
		headerButtons[index].symbol != "i-toggle_rulers" ||
		headerButtons[index].menu ||
		headerToolbarGroup(idToggleLayoutRulers) != headerToolbarGroup(idToggleLayoutGrid) {
		t.Fatal("ruler button must use the approved icon in the grid group")
	}
	count := 0
	for _, id := range comparisonLocalActions {
		if id == idToggleLayoutRulers {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly one reader-local ruler action, got %d", count)
	}

	primary, secondary := &documentTab{}, &documentTab{rulerVisible: true}
	a := &app{activeTab: primary}
	a.view = &documentView{app: a}
	a.comparison.tab = secondary
	other := &documentView{app: a, secondary: true}
	button := headerButtons[index]
	for _, locale := range []struct {
		key uiLocale
		show, hide string
	}{
		{uiCzech, "Zobrazit pravítka", "Skrýt pravítka"},
		{uiEnglish, "Show rulers", "Hide rulers"},
	} {
		a.uiLocale = locale.key
		primary.rulerVisible = false
		if a.activeRulersRequested() || a.commandBarCaption(button) != locale.show {
			t.Fatal("inactive primary ruler caption")
		}
		key, symbol, active := comparisonLocalVisual(other, idToggleLayoutRulers)
		if !active || symbol != button.symbol || a.uiText(key) != locale.hide {
			t.Fatal("secondary ruler state must be independent")
		}
		primary.rulerVisible = true
		if !a.activeRulersRequested() || a.commandBarCaption(button) != locale.hide {
			t.Fatal("active primary ruler caption")
		}
	}
	primary.rulerVisible = false
	a.activeTab, a.comparison.tab = secondary, primary
	if !a.activeRulersRequested() || !a.view.rulersRequested() || other.rulersRequested() {
		t.Fatal("ruler preferences must follow tabs when reader roles swap")
	}
	a.activeTab = nil
	if a.activeRulersRequested() || a.commandBarCaption(button) != "Show rulers" {
		t.Fatal("empty active tab must have inactive ruler state")
	}
}
