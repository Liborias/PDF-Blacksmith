package main

import (
	"encoding/json"
	"math"
	"testing"
)

func TestMeasurementUnitsPhysicalInch(t *testing.T) {
	for _, c := range []struct {
		unit measurementUnit
		symbol string
		inch float64
	}{
		{measureMillimetre, "mm", 25.4},
		{measureCentimetre, "cm", 2.54},
		{measureInch, "in", 1},
		{measurePoint, "pt", 72},
		{measurePica, "pc", 6},
		{measurePixel, "px", 96},
	} {
		if u, ok := measurementUnitFromSymbol(c.symbol); !ok || u != c.unit || u.symbol() != c.symbol {
			t.Fatal(c, u, ok)
		}
		points, ok := c.unit.toPoints(c.inch)
		if !ok || math.Abs(points-72) > 1e-12 {t.Fatal(c, points, ok)}
		value, ok := c.unit.fromPoints(72)
		if !ok || math.Abs(value-c.inch)>1e-12 {t.Fatal(c,value,ok)}
		for _, pt := range []float64{0,-250.5,0.00001234,595.2755905511812,841.8897637795276,1e10} {
			value, ok := c.unit.fromPoints(pt)
			if !ok {t.Fatal(c,pt)}
			back, ok := c.unit.toPoints(value)
			if !ok || math.Abs(back-pt)>math.Max(1e-14,math.Abs(pt)*1e-14) {t.Fatal(c,pt,back)}
		}
		encoded, err := json.Marshal(c.unit)
		if err != nil || string(encoded) != "\"" + c.symbol + "\"" {t.Fatal(c,string(encoded),err)}
		var restored measurementUnit
		if err := json.Unmarshal(encoded,&restored); err != nil || restored!=c.unit {t.Fatal(c,restored,err)}
	}
}

func TestMeasurementUnitsFormattingAndParsing(t *testing.T) {
	for _, c := range []struct{pt float64; unit measurementUnit; dot, comma string}{
		{72,measureMillimetre,"25.4","25,4"},
		{72,measureCentimetre,"2.54","2,54"},
		{72,measurePixel,"96","96"},
		{72,measurePica,"6","6"},
		{72,measureInch,"1","1"},
		{72,measurePoint,"72","72"},
		{-36,measureMillimetre,"-12.7","-12,7"},
		{-0.0001,measurePoint,"0","0"},
		{1.23456,measurePoint,"1.235","1,235"},
	}{
		for _, comma := range []bool{false,true}{
			want:=c.dot;if comma{want=c.comma}
			if got,ok:=formatMeasurementPoints(c.pt,c.unit,comma);!ok||got!=want{t.Fatal(c,got,ok)}
			if pt,ok:=parseMeasurementPoints(want,c.unit);!ok||math.Abs(pt-c.pt)>c.unit.pointsPerUnit()*math.Pow10(-c.unit.displayDecimals())/2+1e-12{t.Fatal(c,pt,ok)}
		}
	}
	for _, raw := range []string{"", ".", "+", "-", "NaN","Inf","1e3","1 mm","1,2.3","1 200","--1","1-2","3/4","1..2"} {
		if _,ok:=parseMeasurementPoints(raw,measureMillimetre);ok {t.Fatal("accepted",raw)}
	}
	if pt,ok:=parseMeasurementPoints(" -.5 ",measureInch);!ok||pt!=-36{t.Fatal(pt,ok)}
}

func TestMeasurementUnitsInvalid(t *testing.T) {
	for _, v:=range []float64{math.NaN(),math.Inf(1),math.Inf(-1)}{
		if _,ok:=measureMillimetre.fromPoints(v);ok{t.Fatal(v)}
		if _,ok:=measureMillimetre.toPoints(v);ok{t.Fatal(v)}
	}
	if _,ok:=measurePixel.fromPoints(math.MaxFloat64);ok{t.Fatal("overflow")}
	if _,ok:=measureInch.toPoints(math.MaxFloat64);ok{t.Fatal("overflow")}
	u:=measurementUnit(255)
	if _,ok:=u.fromPoints(72);ok{t.Fatal("invalid unit")}
	if _,ok:=parseMeasurementPoints("1",u);ok{t.Fatal("invalid unit")}
	if _,ok:=formatMeasurementPoints(72,u,false);ok{t.Fatal("invalid unit")}
	for _, raw:=range []string{`"unknown"`,`""`,`42`,`null`,`{}`,`[]`}{
		u:=measurePica
		if err:=json.Unmarshal([]byte(raw),&u);err!=nil||u!=measureMillimetre{t.Fatal(raw,u,err)}
	}
}


func TestMeasurementUnitsChoiceOrder(t *testing.T){
 choices:=measurementUnitChoices()
 for i, symbol:=range []string{"mm","cm","in","pt","pc","px"}{
  got,ok:=measurementUnitAt(i)
  if !ok||got!=choices[i]||got.symbol()!=symbol||measurementUnitCaptionKey(got)==""{t.Fatal(i,got,ok)}
 }
 for _,i:=range []int{-1,len(choices),99}{if _,ok:=measurementUnitAt(i);ok{t.Fatal(i)}}
 if measurementUnit(255).normalized()!=measureMillimetre{t.Fatal("invalid preference did not fall back")}
}

func TestPrintPaperDimensions(t *testing.T){
 for _,c:=range []struct{u measurementUnit;comma bool;want string}{
 {measureMillimetre,false,"25.4 × 50.8 mm"},{measureCentimetre,true,"2,54 × 5,08 cm"},{measureInch,false,"1 × 2 in"},{measurePoint,false,"72 × 144 pt"},{measurePica,false,"6 × 12 pc"},{measurePixel,false,"96 × 192 px"},
 }{if got,ok:=formatPrintPaperDimensions(72,144,c.u,c.comma);!ok||got!=c.want{t.Fatal(c,got,ok)}}
 for _,v:=range []float64{0,-1,math.NaN(),math.Inf(1)}{if _,ok:=formatPrintPaperDimensions(v,72,measureMillimetre,false);ok{t.Fatal(v)}}
}
