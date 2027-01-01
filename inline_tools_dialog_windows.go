package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"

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
	hwnd, embedded   uintptr
	accept           func(faceTarget, spacingPlan) bool
	recentCount      int
	bold             uintptr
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

func (a *app) closeFontComparison() {
	if c := comparing; c != nil && c.a == a && c.hwnd != 0 {
		destroyWindow.Call(c.hwnd)
	}
}

// Use the application's main message loop. Only the comparison controls should
// consume dialog keys. The reader keeps its own mouse and keyboard handling.
func (a *app) routeFontComparison(msg *winMessage) bool {
	c := comparing
	if c == nil || c.a != a || c.hwnd == 0 || msg.window == 0 {
		return false
	}
	if msg.window != c.hwnd {
		child, _, _ := user32.NewProc("IsChild").Call(c.hwnd, msg.window)
		if child == 0 {
			return false
		}
	}
	ptr := uintptr(unsafe.Pointer(msg))
	if handled, _, _ := isDialogMsg.Call(c.hwnd, ptr); handled == 0 {
		translateMsg.Call(ptr)
		dispatchMsg.Call(ptr)
	}
	runtime.KeepAlive(msg)
	return true
}

func (c *compareFonts) release() {
	if comparing == c {
		comparing = nil
	}
	if c.bold != 0 {
		gdiDelete.Call(c.bold)
		c.bold = 0
	}
	if c.embedded != 0 {
		gdi32.NewProc("RemoveFontMemResourceEx").Call(c.embedded)
		c.embedded = 0
	}
	c.hwnd = 0
	c.accept = nil
}

func (a *app) chooseReplacement(name string, r *fontSwapReport, accept func(faceTarget, spacingPlan) bool) bool {
	a.closeFontComparison()
	c := &compareFonts{a: a, source: name, original: fontLabel(name), targets: r.Targets, index: -1}
	comparing = c
	c.accept = accept
	c.categories = strings.Split(c.tr("Všechny kategorie|Patkové|Bezpatkové|Ozdobné|Rukopisné|Neproporcionální|Symboly|Ostatní", "All categories|Serif|Sans serif|Decorative|Script|Monospace|Symbols|Other"), "|")
	original := name + " · " + c.tr("systémový náhled", "system preview")
	if f := r.Original; f != nil && len(f.Preview) > 0 && len(f.Alias) > 0 {
		var n uint32
		handle, _, _ := gdi32.NewProc("AddFontMemResourceEx").Call(uintptr(unsafe.Pointer(&f.Preview[0])), uintptr(len(f.Preview)), 0, uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(f.Preview)
		if handle != 0 {
			c.embedded = handle
			c.original = f.Alias
			original = name
		}
	}
	var d toolsDialog
	d.init(a.uiText("tx.font"), 518, 384)
	label := func(x, y, w uint16, s string) { d.add(65535, 0x82, x, y, w, 13, 0x80, s) }
	label(12, 9, 142, c.tr("Hledat systémové písmo", "Find a system font"))
	label(158, 9, 108, c.tr("Kategorie", "Category"))
	label(270, 9, 155, c.tr("Porovnávat podle", "Compare by"))
	label(430, 9, 78, c.tr("Podobnost od %", "Min. match %"))
	d.add(20, 0x81, 12, 23, 140, 19, 0x810080, "")
	d.add(21, 0x85, 158, 23, 106, 156, 0x210003, "")
	d.add(30, 0x85, 270, 23, 154, 110, 0x210003, "")
	d.add(22, 0x81, 430, 23, 76, 19, 0x812080, "0")
	d.add(23, 0x83, 12, 48, 494, 90, 0xa10151, "")
	d.add(24, 0x81, 12, 143, 494, 20, 0x810080, fontSample(a.uiLocale))
	label(12, 169, 494, c.tr("Původní · ", "Original · ")+original)
	d.add(25, 0x82, 12, 183, 494, 32, 13, "")
	d.add(26, 0x82, 12, 219, 494, 32, 13, "")
	spin := func(edit, up, y uint16) {
		d.add(edit, 0x81, 410, y, 76, 21, 0x810080, "0")
		d.add(up, 0x80, 487, y, 19, 11, 0, "▴")
		d.add(up+1, 0x80, 487, y+11, 19, 10, 0, "▾")
	}
	d.add(31, 0x80, 12, 259, 220, 18, 0x10003, c.tr("Přizpůsobit skutečnou výšku znaků", "Match actual glyph height"))
	label(237, 262, 170, c.tr("Ruční korekce výšky (pt)", "Height correction (pt)"))
	spin(32, 33, 257)
	d.add(27, 0x80, 12, 285, 220, 18, 0x10003, c.tr("Automatické proložení", "Automatic tracking"))
	label(237, 288, 170, c.tr("Ruční korekce proložení (‰ em)", "Tracking correction (‰ em)"))
	spin(28, 35, 283)
	d.add(29, 0x80, 12, 310, 220, 18, 0x10003, c.tr("Automatická délka řádku", "Match original line length"))
	label(237, 313, 170, c.tr("Ruční korekce délky (%)", "Length correction (%)"))
	spin(39, 37, 308)
	label(12, 332, 494, c.tr("Bez zaškrtnutí platí jen ruční korekce. Jinak upravuje automatický výsledek. Náhled 12 pt.", "Unchecked uses manual corrections alone. Checked applies them after automatic adjustment. Preview at 12 pt."))
	d.add(1, 0x80, 276, 352, 140, 22, 0x10001, a.uiText("tx.font"))
	d.add(2, 0x80, 422, 352, 84, 22, 0x10000, a.uiText("win32.redact.close"))
	c.bold, _, _ = gdi32.NewProc("CreateFontW").Call(uintptr(-a.scale(13)), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wideString("Segoe UI"))))
	h, _, _ := user32.NewProc("CreateDialogIndirectParamW").Call(a.instance, uintptr(unsafe.Pointer(&d[0])), a.window, compareProc, 0)
	runtime.KeepAlive(d)
	if h == 0 {
		c.release()
		return false
	}
	user32.NewProc("ShowWindow").Call(h, 5)
	return true
}
func dlgControl(h, id uintptr) uintptr { v, _, _ := user32.NewProc("GetDlgItem").Call(h, id); return v }
func compareMessage(h, m, w, l uintptr) uintptr {
	c := comparing
	if c == nil || c.hwnd != 0 && c.hwnd != h {
		return 0
	}
	if m == 0x110 {
		c.hwnd = h
		c.a.applyWindowTheme(h)
	}
	if m == 0x82 { // WM_NCDESTROY also covers destruction of the owner
		c.release()
		return 0
	}
	get := func(id uintptr) uintptr { return dlgControl(h, id) }
	send := func(id, msg, wp, lp uintptr) uintptr { v, _, _ := sendMessage.Call(get(id), msg, wp, lp); return v }
	id, n := w&65535, w>>16
	switch m {
	case 0x136, wmCtlColorText, wmCtlColorButton, wmCtlColorEdit, wmCtlColorList:
		if l == get(24) || l == get(25) || l == get(26) {
			gdiTextColor.Call(w, paperInkColor.win())
			gdiBkColor.Call(w, 0xffffff)
			brush, _, _ := gdi32.NewProc("GetStockObject").Call(0)
			return brush
		}
		bg, brush := panelColor, c.a.panelBrush
		if m == wmCtlColorEdit || m == wmCtlColorList {
			bg, brush = inputColor, c.a.inputBrush
		}
		if brush != 0 {
			gdiTextColor.Call(w, textColor.win())
			gdiBkColor.Call(w, bg.win())
			return brush
		}
	}
	if m == wmClose || m == wmCommand && w == 2 {
		destroyWindow.Call(h)
		return 1
	}
	if m == 0x2b && w == 23 && l != 0 {
		c.drawFace((*buttonDraw)(unsafe.Pointer(l)), get(23))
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
		for _, key := range []uiMessage{"win32.swap.width", "win32.swap.height", "win32.swap.exact"} {
			send(30, 0x143, 0, uintptr(unsafe.Pointer(wideString(c.a.uiText(key)))))
		}
		send(30, 0x14e, 0, 0)
		send(23, 0x1a0, 0, uintptr(c.a.scale(26)))
	} else if m != wmCommand {
		return 0
	}
	if m == wmCommand && id >= 33 && id <= 38 && n == 0 {
		field := uintptr(32)
		if id >= 37 {
			field = 39
		} else if id >= 35 {
			field = 28
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(getText(get(field)), ",", "."), 64)
		step := 0.1
		if id%2 == 0 {
			step = -step
		}
		lo, hi := -500., 500.
		if field == 39 {
			lo, hi = -50, 100
		}
		value := strconv.FormatFloat(math.Min(hi, math.Max(lo, v+step)), 'f', 1, 64)
		if c.a.uiLocale != uiEnglish {
			value = strings.ReplaceAll(value, ".", ",")
		}
		setText(get(field), value)
		return 1
	}
	priority := min(2, max(0, int(int32(send(30, 0x147, 0, 0)))))
	if m == 0x110 || (id == 20 || id == 22) && n == 0x300 || (id == 21 || id == 30) && n == 1 {
		q := strings.ToLower(strings.TrimSpace(getText(get(20))))
		category := int(send(21, 0x147, 0, 0))
		minimum, _ := strconv.Atoi(getText(get(22)))
		send(23, 0xb, 0, 0)
		send(23, 0x184, 0, 0)
		current := ""
		if c.index >= 0 && c.index < len(c.visible) {
			current = c.visible[c.index].Key
		}
		c.filter(q, category, minimum, priority)
		selected := 0
		for i, t := range c.visible {
			if t.Key == current {
				selected = i
			}
			send(23, 0x180, 0, uintptr(unsafe.Pointer(wideString(t.Name))))
		}
		send(23, 0x186, uintptr(selected), 0)
		send(23, 0xb, 1, 0)
		invalidate(get(23))
	}
	c.index = int(int32(send(23, 0x188, 0, 0)))
	tr, err := strconv.ParseFloat(strings.ReplaceAll(getText(get(28)), ",", "."), 64)
	auto := send(27, 0xf0, 0, 0) == 1
	width, widthErr := strconv.ParseFloat(strings.ReplaceAll(getText(get(39)), ",", "."), 64)
	delta, sizeErr := strconv.ParseFloat(strings.ReplaceAll(getText(get(32)), ",", "."), 64)
	var target faceTarget
	valid := c.index >= 0 && c.index < len(c.visible)
	if valid {
		target = c.visible[c.index]
	}
	canMatch := target.HeightRatio > 0 && target.HeightRatio <= 10
	if !canMatch {
		send(31, 0xf1, 0, 0)
	}
	setEnabled(get(31), canMatch)
	match := canMatch && send(31, 0xf0, 0, 0) == 1

	ok := widthErr == nil && width >= -50 && width <= 100 && valid && err == nil && math.Abs(tr) <= 500 && sizeErr == nil && math.Abs(delta) <= 500
	if !ok {
		tr, delta, width = 0, 0, 0
	}
	c.plan = spacingPlan{WidthDelta: width, Auto: auto, Tracking: tr, Fit: send(29, 0xf0, 0, 0) == 1, MatchHeight: match, SizeDelta: delta,
		priority: []string{"width", "height", "exact"}[priority], recent: fontIdentity{key: target.Key, label: strings.TrimSpace(target.Family + " " + target.Style)}}
	setEnabled(get(1), ok)
	invalidate(get(25))
	invalidate(get(26))
	if w == 1 && m == wmCommand && ok {
		if c.accept != nil && c.accept(c.visible[c.index], c.plan) {
			destroyWindow.Call(h)
		}
	}
	return 1
}
func (c *compareFonts) draw(b *buttonDraw, target bool, s string) {
	fillColor(b.dc, b.bounds, paletteColor{255, 255, 255})
	const precision = 64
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
	tracking := 0.
	if target {
		if c.index < 0 || c.index >= len(c.visible) {
			return
		}
		t := c.visible[c.index]
		original := c.a.captionWidth(s, f)
		scale := 1 + c.plan.SizeDelta/12
		if c.plan.MatchHeight {
			scale = t.HeightRatio + c.plan.SizeDelta/12
		}
		if scale <= 0 {
			return
		}
		height = int(math.Round(float64(height) * scale))
		f = font(strings.Split(t.Name, " · ")[0], t.Name)
		if t.Family != "" {
			gdi32.NewProc("DeleteObject").Call(f)
			f = font(t.Family, t.Style)
		}
		defer gdi32.NewProc("DeleteObject").Call(f)
		width := c.a.captionWidth(s, f)
		gaps := max(1, len([]rune(s))-1)
		tracking = c.plan.Tracking * float64(height) / 1000
		if c.plan.Auto {
			tracking += float64(original-width) / float64(gaps)
		}
		advance := float64(width) + tracking*float64(gaps)
		if c.plan.Fit && original > 0 && advance > 0 {
			ratio = float32(float64(original) / advance)
		}
		ratio *= float32(1 + c.plan.WidthDelta/100)
	}
	transform := [6]float32{ratio / precision, 0, 0, 1.0 / precision, 0, 0}
	gdi32.NewProc("SetGraphicsMode").Call(b.dc, 2)
	gdi32.NewProc("SetWorldTransform").Call(b.dc, uintptr(unsafe.Pointer(&transform[0])))
	bounds.right = int32(float32(bounds.right*precision) / ratio)
	bounds.bottom *= precision
	// Explicit cumulative positions survive subpixel scaling and avoid the
	// integer rounding of SetTextCharacterExtra before the world transform.
	if len(s) == 0 {
		return
	}
	old, _, _ := gdiSelect.Call(b.dc, f)
	defer gdiSelect.Call(b.dc, old)
	gdiTextColor.Call(b.dc, paperInkColor.win())
	gdiBkMode.Call(b.dc, 1)
	chars := utf16.Encode([]rune(s))
	advances := make([]int32, len(chars))
	var extent [2]int32
	ok, _, _ := gdi32.NewProc("GetTextExtentExPointW").Call(b.dc, uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)), 0, 0, uintptr(unsafe.Pointer(&advances[0])), uintptr(unsafe.Pointer(&extent[0])))
	if ok == 0 {
		return
	}
	var previous int32
	gaps := 0
	for i, ch := range chars {
		if ch < 0xd800 || ch > 0xdbff {
			gaps++
		}
		end := advances[i] + int32(math.Round(float64(gaps)*tracking))
		advances[i] = end - previous
		previous = end
	}
	gdi32.NewProc("ExtTextOutW").Call(b.dc, 0, uintptr((bounds.bottom-extent[1])/2), 4, uintptr(unsafe.Pointer(&bounds)), uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)), uintptr(unsafe.Pointer(&advances[0])))
}

func (c *compareFonts) recentRank(t faceTarget) int {
	for i, r := range c.a.recentFonts {
		if r.key == t.Key || strings.EqualFold(r.label, strings.TrimSpace(t.Family+" "+t.Style)) ||
			(strings.EqualFold(r.label, t.Family) && (strings.EqualFold(t.Style, "Regular") || t.Style == "")) {
			return i
		}
	}
	return len(c.a.recentFonts)
}

func (c *compareFonts) filter(q string, category, minimum, priority int) {
	c.visible = nil
	c.recentCount = 0
	for _, t := range c.targets {
		if priority != 0 {
			t.Score = t.HeightScore
		}
		if priority == 2 && !t.Exact || !strings.Contains(strings.ToLower(t.Name), q) || category > 0 && category != t.Category || t.Score < float64(minimum) {
			continue
		}
		if c.recentRank(t) < len(c.a.recentFonts) {
			c.recentCount++
		}
		c.visible = append(c.visible, t)
	}
	slices.SortStableFunc(c.visible, func(a, b faceTarget) int {
		if n := c.recentRank(a) - c.recentRank(b); n != 0 {
			return n
		}
		return strings.Compare(strings.ToLower(a.Family+" "+a.Style), strings.ToLower(b.Family+" "+b.Style))
	})
}

func (c *compareFonts) drawFace(b *buttonDraw, list uintptr) {
	i := int(b.itemID)
	if i < 0 || i >= len(c.visible) {
		return
	}
	t := c.visible[i]
	bg, fg, muted := inputColor, textColor, mutedColor
	if b.state&1 != 0 {
		bg, fg, muted = selectionColor, paletteColor{255, 255, 255}, paletteColor{255, 255, 255}
	}
	fillColor(b.dc, b.bounds, bg)
	font, _, _ := sendMessage.Call(list, 0x31, 0, 0)
	r := b.bounds
	d := c.a.scale
	if i == c.recentCount && i > 0 {
		line := r
		line.bottom = line.top + int32(d(1))
		fillColor(b.dc, line, paletteColor{152, 152, 152})
	}
	r.left += int32(d(10))
	right := r.right - int32(d(8))
	r.right = r.left + (right-r.left)*37/100
	name := t.Family
	if name == "" {
		name = t.Name
	}
	drawText(b.dc, name, r, c.bold, fg, 0x8000)
	r.left = r.right + int32(d(6))
	r.right = right - int32(d(194))
	drawText(b.dc, t.Style, r, font, fg, 0x8000)
	r.left = r.right + int32(d(4))
	r.right = right
	info := fmt.Sprintf("%.1f%%", t.Score)
	if t.HeightRatio > 0 {
		info = fmt.Sprintf("↔ %.1f%%   ↕ %.1f%%     %s", t.WidthDiff, t.HeightDiff, info)
	}
	drawText(b.dc, info, r, font, muted, 2)
}
