package main

import (
	"math"
	"slices"
 "strings"
	"testing"
)

func TestLayoutGridKeepsPhysicalSpacingAndOriginWhenClipped(t *testing.T) {
	type line struct {
		position int32
		major    bool
	}
	var got []line
	const pagePoints = 2 * layoutGridMajorPoints
	visitLayoutGridLines(10, 110, 36, 83, pagePoints, 5, func(position int32, major bool) {
		got = append(got, line{position, major})
	})
	want := []line{{40, false}, {50, false}, {60, true}, {70, false}, {80, false}}
	if !slices.Equal(got, want) {
		t.Errorf("clipped grid = %v, want %v", got, want)
	}
}

func TestLayoutGridReducesDensityWithoutDrawingPageBorder(t *testing.T) {
	var got []int32
	const pagePoints = 20 * layoutGridMajorPoints
	visitLayoutGridLines(-4, 36, -10, 40, pagePoints, 5, func(position int32, major bool) {
		if !major {
			t.Error("minor line at low zoom")
		}
		got = append(got, position)
	})
	if want := []int32{2, 8, 14, 20, 26, 32}; !slices.Equal(got, want) {
		t.Errorf("low-zoom grid = %v, want %v", got, want)
	}
	for _, invalid := range []float64{0, math.NaN(), math.Inf(1)} {
		visitLayoutGridLines(0, 100, 0, 100, invalid, 5, func(position int32, _ bool) {
			t.Errorf("page size %f produced line at %d", invalid, position)
		})
	}
}

func TestLayoutGridMeasurementHelp(t *testing.T) {
 for _, tc := range []struct{
  unit measurementUnit
  major, minor string
 }{
  {measureMillimetre, "5 mm", "1 mm"},
  {measureCentimetre, "0.5 cm", "0.1 cm"},
  {measureInch, "≈ 0.1969 in", "≈ 0.0394 in"},
  {measurePoint, "≈ 14.173 pt", "≈ 2.835 pt"},
  {measurePica, "≈ 1.1811 pc", "≈ 0.2362 pc"},
  {measurePixel, "≈ 18.898 px", "≈ 3.78 px"},
  {measurementUnit(255), "5 mm", "1 mm"},
 } {
  for _, locale := range []uiLocale{uiEnglish, uiCzech} {
   major, minor := tc.major, tc.minor
   if locale == uiCzech {
    major = strings.ReplaceAll(major, ".", ",")
    minor = strings.ReplaceAll(minor, ".", ",")
   }
   gotMajor, gotMinor := layoutGridSpacingLabels(tc.unit, locale)
   if gotMajor != major || gotMinor != minor {
    t.Fatalf("%v %s: got %q / %q, want %q / %q", tc.unit, locale, gotMajor, gotMinor, major, minor)
   }
   for _, key := range []uiMessage{uiLayoutGridHelp, uiIconHelpGridDefault, uiIconHelpGridToggle, uiIconHelpGridShown, "win32.LayoutHelp.ShowGrid", "win32.LayoutHelp.HideGrid"} {
    got, ok := layoutGridMeasurementHelp(locale, tc.unit, key)
    if !ok || !strings.Contains(got, major) || !strings.Contains(got, minor) || strings.Contains(got, "%!") || strings.Contains(got, "%s") {
     t.Fatalf("%s %v %s: %q", key, tc.unit, locale, got)
    }
   }
  }
 }
 if got, ok := layoutGridMeasurementHelp(uiCzech, measureInch, uiLayoutGrid); ok || got != "" {
  t.Fatal("unrelated caption changed", got)
 }
}

// The unit labels are not an input to line placement or density selection.
func TestLayoutGridMeasurementLabelsKeepLattice(t *testing.T) {
 type line struct { position int32; major bool }
 for _, extent := range []float64{2*layoutGridMajorPoints, 20*layoutGridMajorPoints} {
  lines := func() []line {
   var out []line
   visitLayoutGridLines(-20, 150, 5, 124, extent, 5, func(p int32, m bool) {
    out = append(out, line{p,m})
   })
   return out
  }
  original := lines()
  if len(original) == 0 { t.Fatal("empty lattice") }
  for _, unit := range measurementUnitChoices() {
   layoutGridSpacingLabels(unit, uiCzech)
   if !slices.Equal(original, lines()) { t.Fatal("grid moved after unit switch", unit) }
  }
 }
}
