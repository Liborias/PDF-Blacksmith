package main

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// Physical measurement preferences are independent of reader zoom, monitor
// DPI, raster resolution and printer DPI. Internal physical values use PDF
// points (72 per inch). Raw PDF user coordinates must first be multiplied by
// the page's UserUnit where applicable; do not reinterpret raw coordinates.
type measurementUnit uint8

const (
	measureMillimetre measurementUnit = iota // zero value is the default
	measureCentimetre
	measureInch
	measurePoint
	measurePica
	measurePixel
)

const (
	measurementPointsPerInch = 72.0
	measurementMMPerInch = 25.4
	measurementReferenceDPI = 96.0
)

// Fixed UI order, shared by the settings dialog and both ruler menus.
func measurementUnitChoices() [6]measurementUnit {
 return [6]measurementUnit{measureMillimetre,measureCentimetre,measureInch,measurePoint,measurePica,measurePixel}
}

func measurementUnitAt(index int)(measurementUnit,bool){
 choices:=measurementUnitChoices()
 if index<0||index>=len(choices){return measureMillimetre,false}
 return choices[index],true
}

func (u measurementUnit) normalized()measurementUnit{
 if u.symbol()==""{return measureMillimetre}
 return u
}

func measurementUnitCaptionKey(u measurementUnit)uiMessage{
 switch u{
 case measureMillimetre:return "win32.Measurement.Millimetres"
 case measureCentimetre:return "win32.Measurement.Centimetres"
 case measureInch:return "win32.Measurement.Inches"
 case measurePoint:return "win32.Measurement.Points"
 case measurePica:return "win32.Measurement.Picas"
 case measurePixel:return "win32.Measurement.Pixels"
 }
 return ""
}

func (u measurementUnit) symbol() string {
	switch u {
	case measureMillimetre:
		return "mm"
	case measureCentimetre:
		return "cm"
	case measureInch:
		return "in"
	case measurePoint:
		return "pt"
	case measurePica:
		return "pc"
	case measurePixel:
		return "px"
	default:
		return ""
	}
}

func (u measurementUnit) pointsPerUnit() float64 {
	switch u {
	case measureMillimetre:
		return measurementPointsPerInch / measurementMMPerInch
	case measureCentimetre:
		return 10 * measurementPointsPerInch / measurementMMPerInch
	case measureInch:
		return measurementPointsPerInch
	case measurePoint:
		return 1
	case measurePica:
		return 12
	case measurePixel:
		return measurementPointsPerInch / measurementReferenceDPI
	default:
		return 0
	}
}

func measurementUnitFromSymbol(symbol string) (measurementUnit, bool) {
	for u := measureMillimetre; u <= measurePixel; u++ {
		if u.symbol() == symbol {
			return u, true
		}
	}
	return measureMillimetre, false
}

// Persist stable unit names rather than ordinal numbers. Missing, unknown
// or malformed unit fields recover to mm without discarding other settings.
func (u measurementUnit) MarshalJSON() ([]byte, error) {
	if u.symbol() == "" {
		u = measureMillimetre
	}
	return json.Marshal(u.symbol())
}

func (u *measurementUnit) UnmarshalJSON(data []byte) error {
	var symbol string
	*u = measureMillimetre
	if json.Unmarshal(data, &symbol) == nil {
		*u, _ = measurementUnitFromSymbol(symbol)
	}
	return nil
}

func measurementFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (u measurementUnit) fromPoints(points float64) (float64, bool) {
	factor := u.pointsPerUnit()
	if factor <= 0 || !measurementFinite(points) {
		return 0, false
	}
	value := points / factor
	if !measurementFinite(value) || (points != 0 && value == 0) {
		return 0, false
	}
	return value, true
}

func (u measurementUnit) toPoints(value float64) (float64, bool) {
	factor := u.pointsPerUnit()
	if factor <= 0 || !measurementFinite(value) {
		return 0, false
	}
	points := value * factor
	if !measurementFinite(points) || (value != 0 && points == 0) {
		return 0, false
	}
	return points, true
}

// Display precision only. Never write a rounded label back to a document
// merely because the user switched units. Editable controls should retain
// their confirmed point value until an actual user edit is validated.
func (u measurementUnit) displayDecimals() int {
	switch u {
	case measureCentimetre, measureInch, measurePica:
		return 4
	default:
		return 3
	}
}

// Return a display value without the unit suffix, so callers can render
// a localized label or put a fixed unit next to an editable field.
func formatMeasurementPoints(points float64, u measurementUnit, comma bool) (string, bool) {
	value, ok := u.fromPoints(points)
	if !ok {
		return "", false
	}
	text := strconv.FormatFloat(value, 'f', u.displayDecimals(), 64)
	text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	if text == "-0" {
		text = "0"
	}
	if comma {
		text = strings.ReplaceAll(text, ".", ",")
	}
	return text, true
}

// An explicitly edited physical value accepts one decimal separator
// (dot or comma), optional sign, and no exponent, unit suffix or grouping.
// Bounds such as nonnegative length vs signed offset belong to the caller.
func parseMeasurementPoints(raw string, u measurementUnit) (float64, bool) {
	s := strings.TrimSpace(raw)
	if len(s) == 0 || len(s) > 64 {
		return 0, false
	}
	digits, separators := 0, 0
	for i, c := range s {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == '.' || c == ',':
			separators++
		case i == 0 && (c == '+' || c == '-'):
		default:
			return 0, false
		}
	}
	if digits == 0 || separators > 1 {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return 0, false
	}
	return u.toPoints(value)
}

// Physical paper labels are display-only; printer tickets and raster metrics remain unchanged.
func formatPrintPaperDimensions(widthPoints,heightPoints float64,u measurementUnit,comma bool)(string,bool){
 if widthPoints<=0||heightPoints<=0{return "",false}
 w,okW:=formatMeasurementPoints(widthPoints,u,comma)
 h,okH:=formatMeasurementPoints(heightPoints,u,comma)
 if !okW||!okH{return "",false}
 return w+" × "+h+" "+u.symbol(),true
}
