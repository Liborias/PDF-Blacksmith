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

func TestLayoutRulerGlobalMeasurementUnit(t *testing.T) {
 primary,secondary:=&documentTab{rulerVisible:true},&documentTab{}
 a:=&app{activeTab:primary,measurementUnit:measureMillimetre}
 a.comparison.tab=secondary
 a.view=&documentView{app:a,viewport:rect{1,2,300,400}}
 a.comparison.view=&documentView{app:a,secondary:true,viewport:rect{301,2,600,400}}
 originalPrimary,originalSecondary:=a.view.viewport,a.comparison.view.viewport
 previous:=a.measurementUnit
 for _,unit:=range measurementUnitChoices(){
  a.setMeasurementUnit(unit)
  if a.view.rulerMeasurementUnit()!=unit||a.comparison.view.rulerMeasurementUnit()!=unit{t.Fatal("reader mismatch",unit)}
  if a.view.viewport!=originalPrimary||a.comparison.view.viewport!=originalSecondary||a.view.canvasDirty||a.comparison.view.canvasDirty{t.Fatal("unit change affected page geometry or raster")}
  if !a.view.rulersRequested()||a.comparison.view.rulersRequested(){t.Fatal("visibility changed with units")}
 }
 // Cancellation uses the previous global setting, not either tab.
 a.setMeasurementUnit(previous)
 if a.view.rulerMeasurementUnit()!=previous||a.comparison.view.rulerMeasurementUnit()!=previous{t.Fatal("cancel did not restore")}
 a.activeTab,a.comparison.tab=secondary,primary
 a.setMeasurementUnit(measurePica)
 if a.view.rulerMeasurementUnit()!=measurePica||a.comparison.view.rulerMeasurementUnit()!=measurePica||a.view.rulersRequested()||!a.comparison.view.rulersRequested(){t.Fatal("role swap")}
 a.setMeasurementUnit(measurementUnit(255))
 if a.measurementUnit!=measurePica{t.Fatal("invalid unit published")}
}
