package main

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

type toolsDialog []uint16

func (d *toolsDialog) str(s string) { *d = append(append(*d, utf16.Encode([]rune(s))...), 0) }
func (d *toolsDialog) init(title string, w, h uint16) {
	*d = toolsDialog{0x08c0, 0x80c8, 0, 0, 0, 0, 0, w, h, 0, 0}
	d.str(title)
	*d = append(*d, 9)
	d.str("Segoe UI")
}
func (d *toolsDialog) add(id, kind, x, y, w, h uint16, style uint32, label string) {
	(*d)[4]++
	if len(*d)%2 != 0 {
		*d = append(*d, 0)
	}
	style |= 0x50000000
	*d = append(*d, uint16(style), uint16(style>>16), 0, 0, x, y, w, h, id, 0xffff, kind)
	d.str(label)
	*d = append(*d, 0)
}
func (d toolsDialog) show(owner, proc uintptr) uintptr {
	ret, _, _ := user32.NewProc("DialogBoxIndirectParamW").Call(0, uintptr(unsafe.Pointer(&d[0])), owner, proc, 0)
	runtime.KeepAlive(d)
	return ret
}

var saveToolsProc = syscall.NewCallback(saveToolsMessage)

func saveToolsMessage(h, m, w, l uintptr) uintptr {
	if m == wmClose {
		w = 2
	} else if m != wmCommand {
		return 0
	}
	if w == 2 || w == 11 || w == 12 {
		user32.NewProc("EndDialog").Call(h, w)
		return 1
	}
	return 0
}

func (a *app) confirmRedactedSave() uintptr {
	var d toolsDialog
	d.init(a.uiText("win32.redact.title"), 352, 102)
	d.add(65535, 0x82, 12, 10, 328, 48, 0x80, a.uiText("tx.warn"))
	d.add(11, 0x80, 12, 69, 104, 22, 0x10000, a.uiText("tx.save"))
	d.add(12, 0x80, 122, 69, 150, 22, 0x10001, a.uiText("tx.copy"))
	d.add(2, 0x80, 278, 69, 62, 22, 0x10000, a.uiText("win32.redact.close"))
	return d.show(a.window, saveToolsProc)
}

type compareFonts struct {
	a                *app
	source, original string
	targets, visible []faceTarget
	index            int
	categories       []string
	plan             spacingPlan
}

func (c *compareFonts) tr(cs, en string) string {
	if c.a.uiLocale == uiEnglish {
		return en
	}
	return cs
}
func fontSample(l uiLocale) string {
	switch strings.Split(string(l), "-")[0] {
	case "en":
		return "The quick brown fox jumps over the lazy dog."
	case "sk":
		return "Kŕdeľ ďatľov učí koňa žrať kôru."
	case "de":
		return "Franz jagt im komplett verwahrlosten Taxi quer durch Bayern."
	case "es":
		return "El veloz murciélago hindú comía feliz cardillo y kiwi."
	}
	return "Příliš žluťoučký kůň úpěl ďábelské ódy."
}

var comparing *compareFonts
var compareProc = syscall.NewCallback(compareMessage)

func (a *app) chooseReplacement(name string, r *fontSwapReport) (faceTarget, spacingPlan, bool) {
	c := &compareFonts{a: a, source: name, original: fontLabel(name), targets: r.Targets, index: -1}
	comparing = c
	defer func() { comparing = nil }()
	c.categories = strings.Split(c.tr("Všechny kategorie|Patkové|Bezpatkové|Ozdobné|Rukopisné|Neproporcionální|Symboly|Ostatní", "All categories|Serif|Sans serif|Decorative|Script|Monospace|Symbols|Other"), "|")
	original := name + " · " + c.tr("systémový náhled", "system preview")
	if f := r.Original; f != nil && len(f.Preview) > 0 && len(f.Alias) > 0 {
		var n uint32
		handle, _, _ := gdi32.NewProc("AddFontMemResourceEx").Call(uintptr(unsafe.Pointer(&f.Preview[0])), uintptr(len(f.Preview)), 0, uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(f.Preview)
		if handle != 0 {
			defer gdi32.NewProc("RemoveFontMemResourceEx").Call(handle)
			c.original = f.Alias
			original = name
		}
	}
	var d toolsDialog
	d.init(a.uiText("tx.font"), 466, 354)
	label := func(y uint16, s string) { d.add(65535, 0x82, 12, y, 440, 13, 0x80, s) }
	label(9, c.tr("Hledat systémové písmo                                      Kategorie                                    Min. podobnost (%)", "Find a system font                                                Category                                     Min. similarity (%)"))
	d.add(20, 0x81, 12, 23, 208, 19, 0x810080, "")
	d.add(21, 0x85, 226, 23, 137, 156, 0x210003, "")
	d.add(22, 0x81, 370, 23, 84, 19, 0x812080, "0")
	d.add(23, 0x83, 12, 48, 442, 90, 0xa10101, "")
	d.add(24, 0x81, 12, 143, 442, 20, 0x810080, fontSample(a.uiLocale))
	label(170, c.tr("Původní · ", "Original · ")+original)
	d.add(25, 0x82, 12, 184, 442, 32, 13, "")
	d.add(26, 0x82, 12, 221, 442, 32, 13, "")
	d.add(27, 0x80, 12, 262, 175, 18, 0x10003, c.tr("Automatické proložení", "Automatic tracking"))
	d.add(65535, 0x82, 190, 265, 186, 16, 0, c.tr("Ruční proložení (1/1000 em)", "Manual tracking (1/1000 em)"))
	d.add(28, 0x81, 378, 261, 76, 19, 0x810080, "0")
	d.add(29, 0x80, 12, 285, 442, 18, 0x10003, c.tr("Přizpůsobit šířku jednotlivých řádků původní délce", "Fit each line to its original length"))
	d.add(1, 0x80, 224, 320, 140, 22, 0x10001, a.uiText("tx.font"))
	d.add(2, 0x80, 370, 320, 84, 22, 0x10000, a.uiText("win32.redact.close"))
	if d.show(a.window, compareProc) == 1 && c.index >= 0 && c.index < len(c.visible) {
		return c.visible[c.index], c.plan, true
	}
	return faceTarget{}, spacingPlan{}, false
}
func dlgControl(h, id uintptr) uintptr { v, _, _ := user32.NewProc("GetDlgItem").Call(h, id); return v }
func compareMessage(h, m, w, l uintptr) uintptr {
	c := comparing
	if c == nil {
		return 0
	}
	get := func(id uintptr) uintptr { return dlgControl(h, id) }
	send := func(id, msg, wp, lp uintptr) uintptr { v, _, _ := sendMessage.Call(get(id), msg, wp, lp); return v }
	id, n := w&65535, w>>16
	if m == wmClose || m == wmCommand && w == 2 {
		user32.NewProc("EndDialog").Call(h, 2)
		return 1
	}
	if m == 0x2b && (w == 25 || w == 26) && l != 0 {
		b := (*buttonDraw)(unsafe.Pointer(l))
		c.draw(b, w == 26, getText(get(24)))
		return 1
	}
	if m == 0x110 {
		for _, s := range c.categories {
			send(21, 0x143, 0, uintptr(unsafe.Pointer(wideString(s))))
		}
		send(21, 0x14e, 0, 0)
	} else if m != wmCommand {
		return 0
	}
	if m == 0x110 || (id == 20 || id == 22) && n == 0x300 || id == 21 && n == 1 {
		q := strings.ToLower(strings.TrimSpace(getText(get(20))))
		category := int(send(21, 0x147, 0, 0))
		minimum, _ := strconv.Atoi(getText(get(22)))
		send(23, 0xb, 0, 0)
		send(23, 0x184, 0, 0)
		c.visible = nil
		for _, t := range c.targets {
			if !strings.Contains(strings.ToLower(t.Name), q) || category > 0 && category != t.Category || t.Score < float64(minimum) {
				continue
			}
			c.visible = append(c.visible, t)
			label := t.Name
			if t.Category > 0 && t.Category < len(c.categories) {
				label = fmt.Sprintf("%.1f%% · %s · %s", t.Score, c.categories[t.Category], label)
			}
			send(23, 0x180, 0, uintptr(unsafe.Pointer(wideString(label))))
		}
		send(23, 0x186, 0, 0)
		send(23, 0xb, 1, 0)
		invalidate(get(23))
	}
	c.index = int(int32(send(23, 0x188, 0, 0)))
	tr, err := strconv.ParseFloat(strings.ReplaceAll(getText(get(28)), ",", "."), 64)
	auto := send(27, 0xf0, 0, 0) == 1
	if auto {
		tr = 0
		err = nil
	}
	c.plan = spacingPlan{auto, tr, send(29, 0xf0, 0, 0) == 1}
	ok := c.index >= 0 && c.index < len(c.visible) && err == nil && math.Abs(tr) <= 500
	setEnabled(get(28), !auto)
	setEnabled(get(1), ok)
	invalidate(get(25))
	invalidate(get(26))
	if w == 1 && m == wmCommand && ok {
		user32.NewProc("EndDialog").Call(h, 1)
	}
	return 1
}
func (c *compareFonts) draw(b *buttonDraw, target bool, s string) {
	fillColor(b.dc, b.bounds, paletteColor{255, 255, 255})
	const precision = 16
	height := precision * c.a.scale(23)
	font := func(name, style string) uintptr {
		weight, italic := 400, 0
		style = strings.ToLower(style)
		if strings.Contains(style, "bold") {
			weight = 700
		}
		if strings.Contains(style, "italic") || strings.Contains(style, "oblique") {
			italic = 1
		}
		h, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(-height), 0, 0, 0, uintptr(weight), uintptr(italic), 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wideString(name))))
		return h
	}
	f := font(c.original, c.source)
	defer gdi32.NewProc("DeleteObject").Call(f)
	saved, _, _ := gdi32.NewProc("SaveDC").Call(b.dc)
	defer gdi32.NewProc("RestoreDC").Call(b.dc, saved)
	bounds := b.bounds
	ratio := float32(1)
	if target {
		if c.index < 0 || c.index >= len(c.visible) {
			return
		}
		t := c.visible[c.index]
		original := c.a.captionWidth(s, f)
		f = font(strings.Split(t.Name, " · ")[0], t.Name)
		if t.Family != "" {
			gdi32.NewProc("DeleteObject").Call(f)
			f = font(t.Family, t.Style)
		}
		defer gdi32.NewProc("DeleteObject").Call(f)
		width := c.a.captionWidth(s, f)
		gaps := max(1, utf8.RuneCountInString(s)-1)
		spacing := c.plan.Tracking * float64(height) / 1000
		if c.plan.Auto {
			spacing = float64(original-width) / float64(gaps)
		}
		extra := int(math.Round(spacing))
		gdi32.NewProc("SetTextCharacterExtra").Call(b.dc, uintptr(extra))
		if c.plan.Fit && original > 0 && width+extra*gaps > 0 {
			ratio = float32(original) / float32(width+extra*gaps)
		}
	}
	transform := [6]float32{ratio / precision, 0, 0, 1.0 / precision, 0, 0}
	gdi32.NewProc("SetGraphicsMode").Call(b.dc, 2)
	gdi32.NewProc("SetWorldTransform").Call(b.dc, uintptr(unsafe.Pointer(&transform[0])))
	bounds.right = int32(float32(bounds.right*precision) / ratio)
	bounds.bottom *= precision
	drawText(b.dc, s, bounds, f, paletteColor{30, 30, 30}, 0x800)
}
