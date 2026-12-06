package main

import (
 "encoding/json"
 "errors"
)

type interfacePreferences struct {
	Locale uiLocale `json:"locale"`
	Theme  uiTheme  `json:"theme"`
	MeasurementUnit measurementUnit `json:"measurementUnit"`
}

func decodeInterfacePreferences(data []byte, fallbackLocale uiLocale) interfacePreferences {
	settings := interfacePreferences{Locale: fallbackLocale, Theme: uiPalettes.Default}
	var stored interfacePreferences
	if json.Unmarshal(data, &stored) != nil {
		return settings
	}
	if stored.Locale == uiCzech || stored.Locale == uiEnglish {
		settings.Locale = stored.Locale
	}
	settings.MeasurementUnit = stored.MeasurementUnit
	if uiPalettes.colors(stored.Theme) != nil {
		settings.Theme = stored.Theme
	}
	return settings
}

// Persist first, then return the new snapshot. Neither a canceled menu nor
// a failed settings write may publish a new global measurement choice.
func persistMeasurementPreference(current interfacePreferences, unit measurementUnit, save func(interfacePreferences)error)(interfacePreferences,error){
 if unit.symbol()==""{return current,errors.New("invalid measurement unit")}
 if current.MeasurementUnit==unit{return current,nil}
 next:=current
 next.MeasurementUnit=unit
 if err:=save(next);err!=nil{return current,err}
 return next,nil
}
