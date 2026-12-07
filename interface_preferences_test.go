package main

import (
	"encoding/json"
 "errors"
	"testing"
)

func TestInterfacePreferencesRoundTrip(t *testing.T) {
	for _, palette := range uiPaletteOrder {
		for _, mode := range []string{"dark", "light"} {
			want := interfacePreferences{Locale: uiEnglish, Theme: uiTheme{Palette: palette, Mode: mode}}
			data, err := json.Marshal(want)
			if err != nil {
				t.Fatal(err)
			}
			if got := decodeInterfacePreferences(data, uiCzech); got != want {
				t.Errorf("%s/%s got %+v, want %+v", palette, mode, got, want)
			}
			next := want.Theme.oppositeMode()
			if next.Palette != palette || next.Mode == mode || next.oppositeMode() != want.Theme {
				t.Errorf("cannot switch %s/%s without changing palette: %+v", palette, mode, next)
			}
		}
	}
}

func TestInterfacePreferencesFallback(t *testing.T) {
	for _, invalid := range []string{
		"",
		"{",
		`{"locale":"de-DE","theme":{"palette":"unknown","mode":"light"}}`,
		`{"theme":{"palette":"olive","mode":"other"}}`,
	} {
		want := interfacePreferences{Locale: uiEnglish, Theme: uiPalettes.Default}
		if got := decodeInterfacePreferences([]byte(invalid), uiEnglish); got != want {
			t.Errorf("%q got %+v, want %+v", invalid, got, want)
		}
	}
}

func TestInterfacePreferencesMeasurementUnit(t *testing.T) {
	for u := measureMillimetre; u <= measurePixel; u++ {
		want := interfacePreferences{Locale: uiEnglish, Theme: uiPalettes.Default, MeasurementUnit: u}
		data, err := json.Marshal(want)
		if err != nil {t.Fatal(err)}
		if got := decodeInterfacePreferences(data, uiCzech); got != want {t.Fatal(u,got,want)}
	}
	// Old preference files and malformed units keep their valid theme
	// and language, falling back only for the missing/invalid field.
	for _, raw := range []string{
		`{"locale":"en-US","theme":{"palette":"olive","mode":"light"}}`,
		`{"locale":"en-US","theme":{"palette":"olive","mode":"light"},"measurementUnit":"bad"}`,
		`{"locale":"en-US","theme":{"palette":"olive","mode":"light"},"measurementUnit":42}`,
	} {
		base := decodeInterfacePreferences([]byte(raw), uiCzech)
		if base.MeasurementUnit != measureMillimetre || base.Locale != uiEnglish || base.Theme != (uiTheme{Palette:"olive",Mode:"light"}) {t.Fatal(raw,base)}
	}
}

func TestInterfacePreferencesPersistMeasurement(t *testing.T) {
 current:=interfacePreferences{Locale:uiEnglish,Theme:uiPalettes.Default,MeasurementUnit:measureCentimetre}
 calls:=0
 fail:=errors.New("disk unavailable")
 next,err:=persistMeasurementPreference(current,measurePixel,func(p interfacePreferences)error{
  calls++
  if p.Locale!=current.Locale||p.Theme!=current.Theme||p.MeasurementUnit!=measurePixel{t.Fatal(p)}
  return fail
 })
 if !errors.Is(err,fail)||next!=current||calls!=1{t.Fatal(next,err,calls)}
 next,err=persistMeasurementPreference(current,measurePica,func(p interfacePreferences)error{calls++;return nil})
 if err!=nil||next.MeasurementUnit!=measurePica||next.Locale!=current.Locale||next.Theme!=current.Theme||calls!=2{t.Fatal(next,err,calls)}
 next,err=persistMeasurementPreference(current,current.MeasurementUnit,func(p interfacePreferences)error{t.Fatal("unnecessary write");return nil})
 if err!=nil||next!=current{t.Fatal(next,err)}
 next,err=persistMeasurementPreference(current,measurementUnit(255),func(p interfacePreferences)error{t.Fatal("invalid unit persisted");return nil})
 if err==nil||next!=current{t.Fatal(next,err)}
}
