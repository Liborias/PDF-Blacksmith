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
  {measureMillimetre, "10 mm", "0.2 mm"},
  {measureCentimetre, "1 cm", "0.02 cm"},
  {measureInch, "1 in", "≈ 0.0312 in"},
  {measurePoint, "72 pt", "0.2 pt"},
  {measurePica, "6 pc", "≈ 0.1667 pc"},
  {measurePixel, "100 px", "1 px"},
  {measurementUnit(255), "10 mm", "0.2 mm"},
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

func TestLayoutGridAdaptiveFineSpacing(t *testing.T){
 for _,unit:=range measurementUnitChoices(){
  d:=layoutGridDivisions(unit)
  points,_:=unit.toPoints(d[3]*20)
  var got []int32
  visitAdaptiveLayoutGridLines(10,210,25,90,points,5,unit,func(p int32,_ layoutGridTier){got=append(got,p)})
  if !slices.Equal(got,[]int32{30,40,50,60,70,80}){t.Fatalf("unit %v: %v",unit,got)}
 }
}

func TestLayoutGridAdaptiveTiers(t *testing.T){
 var got []layoutGridTier
 visitAdaptiveLayoutGridLines(0,600,0,600,60*measureMillimetre.pointsPerUnit(),5,measureMillimetre,func(p int32,tier layoutGridTier){if p==10||p==50||p==100{got=append(got,tier)}})
 if !slices.Equal(got,[]layoutGridTier{gridFine,gridSecondary,gridPrimary}){t.Fatal(got)}
}
