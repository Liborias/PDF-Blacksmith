package main

import "math"

const layoutGridMajorPoints = 5 * 72.0 / 25.4
const layoutGridMinorPoints = layoutGridMajorPoints / 5

// Unit changes affect help text only, never the fixed physical lattice.
func layoutGridSpacingLabels(unit measurementUnit, locale uiLocale) (major, minor string) {
 unit = unit.normalized()
 label := func(points float64) string {
  value, _ := formatMeasurementPoints(points, unit, locale == uiCzech)
  prefix := ""
  if unit != measureMillimetre && unit != measureCentimetre { prefix = "≈ " }
  return prefix + value + " " + unit.symbol()
 }
 return label(layoutGridMajorPoints), label(layoutGridMinorPoints)
}

// Resolve the grid's existing semantic help keys using unit-aware
// catalog patterns. Other controls continue to resolve their own keys.
func layoutGridMeasurementHelp(locale uiLocale, unit measurementUnit, key uiMessage) (string, bool) {
 var pattern uiMessage
 switch key {
 case uiLayoutGridHelp, uiIconHelpGridDefault, uiIconHelpGridToggle:
  pattern = "win32.LayoutHelp.GridSpacing"
 case uiIconHelpGridShown:
  pattern = "win32.LayoutHelp.GridSpacingShown"
 case "win32.LayoutHelp.ShowGrid":
  pattern = "win32.LayoutHelp.ShowGridUnits"
 case "win32.LayoutHelp.HideGrid":
  pattern = "win32.LayoutHelp.HideGridUnits"
 default:
  return "", false
 }
 major, minor := layoutGridSpacingLabels(unit, locale)
 return locale.formatMessage(localizedMessage{key: pattern, args: []any{major, minor}}), true
}

// Visit only the visible interior lines. At low zoom skip dense divisions
// while keeping the grid anchored to the page, even when the page is panned.
func visitLayoutGridLines(start, end, clipStart, clipEnd int32, pagePoints, minimumGap float64, visit func(int32, bool)) {
	if start >= end || pagePoints <= 0 {
		return
	}
	clipStart, clipEnd = max(start+1, clipStart), min(end, clipEnd)
	if clipStart >= clipEnd {
		return
	}
	origin := float64(start)
	step := (float64(end) - origin) * layoutGridMajorPoints / pagePoints
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		return
	}
	minimumGap = max(1, minimumGap)
	majorEvery := 1
	if step/5 >= minimumGap {
		step /= 5
		majorEvery = 5
	} else if step < minimumGap {
		step *= math.Ceil(minimumGap / step)
	}
	first := max(1, int(math.Ceil((float64(clipStart)-origin-0.5)/step)))
	for index := first; ; index++ {
		position := origin + math.Round(float64(index)*step)
		if position >= float64(clipEnd) {
			break
		}
		visit(int32(position), index%majorEvery == 0)
	}
}
