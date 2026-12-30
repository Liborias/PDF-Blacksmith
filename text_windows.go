package main

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const idPanelReplaceFace = 19571

const (
	idTextTab = 280 + iota
	_
	idTextFont
	idTextBold
	idTextItalic
	idTextUnderline
	_
	idTextCopy
	idTextUndo
	idTextOCR
)

const (
	textObject = iota
	textBlock
	textRectangle
	textLasso
	textFrame
	textCrossing
)

var textAlignments = []string{"left", "center", "right", "justify"}

type textSelection struct {
	history                        *canvasSelectionState
	inventory                      inventoryTarget
	layerObjectAction              int
	source, generation, mode, tool int
	point, tolerance               textPoint
	dragEnd textPoint
	textDrag, caretGesture bool
	polygon                        []textPoint
	box                            string
	automatic, paragraphRequested  bool
	combined, insertPoint          bool
	change                         selectionChange
	resumeRange                    *textRangeResume
	moved *movedCanvasSelection
}

type textRangeResume struct {
	block, start, end int
	content string
}

type textPanel struct {
	catalog inlineCatalog
	font, size, original, report                      uintptr
	width, leading, tracking                          uintptr
	baselineShift                                     uintptr
	charScale, charScalePresets                       uintptr
	wordSpace                                         uintptr
	paragraphFields                                   [paragraphFieldCount]uintptr
	indentSteps                                       [2]uintptr
	inkButton, strike uintptr
	superscript, subscript, smallCaps                 uintptr
	actionMask uint8
	regular, bold, italic, underline, copy, replaceFace, redact, swapPriority, ocr uintptr
	modes                                             [5]uintptr
	alignments                                        [4]uintptr
	typography                                        [6]uintptr
	mode, alignment                                   int
	fonts, fontKeys                                   []string
	fontNames                                         map[string]string
	model                                             *textPage
	pick                                              textSelection
	flow                                              textFlow
	dim                                               textPoint
	rotation                                          int
	explicitParagraph                                 bool
	inline                                            inlineTextEditor
	afterEdit                                         func(int)
}

const (
	idTextChooseInk = 1791
	idTextStrike     = 1792
	idTextSuperscript = 1793
	idTextSubscript   = 1794
	idTextSmallCaps   = 1795
	idTextBaselineHelp = 1796
	idTextCharScaleHelp = 1797
	idTextCharScalePresets = 1798
	idTextWordSpaceHelp = 1799
)
const idTextMetricHelpFirst = 1880
const idTextParagraphSpaceHelp = 1883
const idTextIndentLess = idTextParagraphSpaceHelp + paragraphFieldCount
const idTextIndentMore = idTextIndentLess + 1
const (
 uiTextChooseInk uiMessage = "win32.text.ChooseInk"
 uiTextChooseInkHelp uiMessage = "win32.text.ChooseInkHelp"
)

func (a *app) buildTextPanel() {
	p := &a.textTool
	section := a.beginPropertySection(uiTextSelection, 16, uiTextSelectionHelp)
	for index, mode := range [...]struct {
		value int
		label uiMessage
	}{
		{textObject, uiTextCursorSelection},
		{textRectangle, uiTextRectangleSelection},
		{textLasso, uiTextLassoSelection},
		{textFrame, uiTextParagraphFrame},
	} {
		id := idTextSelectObject + mode.value
		if mode.value == textFrame {
			id = idTextNewFrame
		}
		p.modes[mode.value] = a.uiTextIconButton(mode.label, id, 16+index*40, 42, 34)
		watchNavigationHover(p.modes[mode.value])
	}
	section.instructions = uiTextSelectionInstructions
	a.addPropertyIconHelpRow(80, uiIconHelpTextSelectDefault, []propertyIconHelpItem{
		{p.modes[textObject], "", uiIconHelpTextCursor},
		{p.modes[textRectangle], "", uiIconHelpTextRectangle},
		{p.modes[textLasso], "", uiIconHelpTextLasso},
		{p.modes[textFrame], "", uiIconHelpTextFrame},
	})
	a.beginPropertySection(uiTextFormat, 139, uiTextFormatHelp)
	p.original = a.add("STATIC", "", 0, 16, 181, 158, 21, 0x4000, 0, a.normalFont)
	a.uiLabel(uiFont, 16, 209, 205, false)
	a.uiLabel(uiFontSize, 220, 209, 78, false)
	p.fonts = a.installedTextFonts()
	p.fontKeys = p.fonts
	p.font = a.combo(idTextFont, 16, 231, 194, p.fonts)
	p.size = a.edit(220, 231, 70, false)
	a.bindUIHelp(p.font, uiFont)
	a.bindUIHelp(p.size, uiFontSize)
	p.typography[0] = a.uiTextIconButton(uiSmallerType, idTextSmaller, 180, 176, 32)
	p.typography[1] = a.uiTextIconButton(uiLargerType, idTextLarger, 216, 176, 32)
	p.typography[2] = a.uiTextIconButton(uiTypeSizes, idTextSizes, 291, 231, 23)
	a.addPropertyIconHelpRow(263, uiIconHelpTextSizeDefault, []propertyIconHelpItem{
		{p.typography[0], "", uiSmallerType},
		{p.typography[1], "", uiLargerType},
		{p.typography[2], "", uiTypeSizes},
	})
	p.regular = a.uiTextIconButton(uiRegular, idTextRegular, 16, 317, 32)
	p.bold = a.uiTextIconButton(uiBold, idTextBold, 52, 317, 32)
	p.italic = a.uiTextIconButton(uiItalic, idTextItalic, 88, 317, 32)
	p.underline = a.uiTextIconButton(uiUnderline, idTextUnderline, 124, 317, 32)
	p.strike = a.uiTextIconButton(uiTextStrike, idTextStrike, 160, 317, 32)
	p.inkButton = a.uiButton(uiTextChooseInk,idTextChooseInk,200,317,114,0)
	a.bindUIHelp(p.inkButton,uiTextChooseInkHelp)
	watchNavigationHover(p.inkButton)
	a.addPropertyIconHelpRow(355, uiIconHelpTextStyleDefault, []propertyIconHelpItem{
		{p.regular, "", uiIconHelpTextRegular},
		{p.bold, "", uiIconHelpTextBold},
		{p.italic, "", uiIconHelpTextItalic},
		{p.underline, "", uiIconHelpTextUnderline},
		{p.strike, "", uiTextStrikeHelp},
		{p.inkButton, "", uiTextChooseInkHelp},
	})
	a.iconHelpRows[len(a.iconHelpRows)-1].multipleActive = true
	for i, name := range []uiMessage{uiAlignLeft, uiAlignCenter, uiAlignRight, uiJustify} {
		p.alignments[i] = a.uiTextIconButton(name, idTextAlignLeft+i, 16+i*36, 409, 32)
	}
	a.addPropertyIconHelpRow(447, uiIconHelpTextAlignmentDefault, []propertyIconHelpItem{
		{p.alignments[0], "", uiIconHelpTextAlignLeft},
		{p.alignments[1], "", uiIconHelpTextAlignCenter},
		{p.alignments[2], "", uiIconHelpTextAlignRight},
		{p.alignments[3], "", uiIconHelpTextJustify},
	})
	a.uiLabel(uiTextWidth, 42, 503, 70, false)
	a.uiLabel(uiLineSpacing, 144, 503, 70, false)
	a.uiLabel(uiTracking, 246, 503, 68, false)
	p.width = a.edit(16, 531, 70, false)
	p.leading = a.edit(118, 531, 70, false)
	p.tracking = a.edit(220, 531, 70, false)
	descriptions := [...]uiMessage{
		uiTextWidthHelp,
		uiLineSpacingHelp,
		uiTrackingHelp,
	}
	var metricHelp []propertyIconHelpItem
	for i, control := range []uintptr{p.width, p.leading, p.tracking} {
		a.bindUIHelp(control, descriptions[i])
		watchNavigationHover(control)
		p.typography[i+3] = a.uiTextIconButton(descriptions[i], idTextWidths+i, 87+i*102, 531, 23)
		a.bindUIHelp(p.typography[i+3], descriptions[i])
		symbol := [...]string{"i-font_width","i-line_spacing","i-letter_spacing"}[i]
		info := a.uiTextIconButton(descriptions[i],idTextMetricHelpFirst+i,16+i*102,498,23)
		a.bindUIHelp(info,descriptions[i])
		watchNavigationHover(info)
		metricHelp=append(metricHelp,propertyIconHelpItem{info,symbol,descriptions[i]},
			propertyIconHelpItem{control,"",descriptions[i]},
			propertyIconHelpItem{p.typography[i+3],"",descriptions[i]})
	}
	a.addPropertyIconHelpRow(563, uiIconHelpTextMetricsDefault, metricHelp)
	a.addingSection = 0
	p.copy = a.uiTextIconButton(uiCopyText, idTextCopy, 16, 611, 34)
	p.ocr = a.uiTextIconButton(uiOCRSelection, idTextOCR, 96, 611, 34)
	a.addPropertyIconHelpRow(649, uiIconHelpTextActionsDefault, []propertyIconHelpItem{
		{p.copy, "i-copy", uiIconHelpTextCopy},
		{p.ocr, "", uiIconHelpTextOCR},
	})
	a.beginPropertySection("win32.swap.panel", 701, "win32.swap.help")
	p.swapPriority=a.uiCombo(19580,16,731,298,[]uiMessage{"win32.swap.width","win32.swap.height","win32.swap.exact","win32.swap.az"})
	a.bindUIHelp(p.swapPriority,"win32.swap.help")
	p.replaceFace = a.uiButton("win32.FontCheck.Check", idPanelReplaceFace, 16, 767, 298, 0)
	a.beginPropertySection("win32.redact.title", 817, "win32.redact.help")
	p.redact = a.uiButton("win32.redact.preview", idRedactionPreview, 16, 847, 298, 0)
	a.bindUIHelp(p.redact, "win32.redact.help")
	a.addingSection = 0
	p.report = a.readout(16, 897, 298, 82)
	a.beginPropertySection(uiTextAdvancedTypography, 996, uiTextAdvancedScope)
	p.smallCaps = a.uiTextIconButton(uiTextSmallCaps, idTextSmallCaps, 16, 1024, 32)
	p.superscript = a.uiTextIconButton(uiTextSuperscript, idTextSuperscript, 52, 1024, 32)
	p.subscript = a.uiTextIconButton(uiTextSubscript, idTextSubscript, 88, 1024, 32)
	baselineHelp := a.uiTextIconButton(uiTextBaselineShift, idTextBaselineHelp, 16, 1112, 23)
	a.uiLabel(uiTextBaselineShift, 45, 1112, 160, false)
	p.baselineShift = a.edit(218, 1107, 90, false)
	a.bindUIHelp(p.baselineShift, uiTextBaselineShiftHelp)
	a.bindUIHelp(baselineHelp, uiTextBaselineShiftHelp)
	watchNavigationHover(baselineHelp)
	charScaleHelp := a.uiTextIconButton(uiTextCharScale, idTextCharScaleHelp, 16, 1148, 23)
	a.uiLabel(uiTextCharScale, 45, 1148, 160, false)
	p.charScale = a.edit(218, 1143, 64, false)
	p.charScalePresets = a.uiTextIconButton(uiTextCharScalePresets, idTextCharScalePresets, 285, 1143, 23)
	a.bindUIHelp(p.charScale, uiTextCharScaleHelp)
	a.bindUIHelp(charScaleHelp, uiTextCharScaleHelp)
	watchNavigationHover(charScaleHelp)
	watchNavigationHover(p.charScalePresets)
	wordSpaceHelp := a.uiTextIconButton(uiTextWordSpace, idTextWordSpaceHelp, 16, 1184, 23)
	a.uiLabel(uiTextWordSpace, 45, 1184, 170, false)
	p.wordSpace = a.edit(218, 1179, 90, false)
	a.bindUIHelp(p.wordSpace, uiTextWordSpaceHelp)
	a.bindUIHelp(wordSpaceHelp, uiTextWordSpaceHelp)
	watchNavigationHover(wordSpaceHelp)
	a.addPropertyIconHelpRow(1062, uiTextAdvancedScope, []propertyIconHelpItem{
		{p.smallCaps, "", uiTextSmallCapsHelp},
		{p.superscript, "", uiTextSuperscriptHelp},
		{p.subscript, "", uiTextSubscriptHelp},
		{baselineHelp, "i-baseline_up", uiTextBaselineShiftHelp},
		{p.baselineShift, "", uiTextBaselineShiftHelp},
		{charScaleHelp, "i-font_width", uiTextCharScaleHelp},
		{p.charScale, "", uiTextCharScaleHelp},
		{p.charScalePresets, "", uiTextCharScalePresets},
		{wordSpaceHelp, "i-word_spacing", uiTextWordSpaceHelp},
		{p.wordSpace, "", uiTextWordSpaceHelp},
	})
	a.beginPropertySection(uiTextParagraphAdvanced, 1222, uiTextParagraphSpacingHelp)
	var paragraphHelp []propertyIconHelpItem
	labels := [...]uiMessage{uiTextParagraphBefore, uiTextParagraphAfter, uiTextParagraphLeft,
		uiTextParagraphRight, uiTextParagraphFirst}
	icons := [...]string{"i-paragraph_spacing", "i-paragraph_spacing", "i-indent_increase", "i-indent_decrease", "i-paragraph"}
	for i, label := range labels {
		y := 1254 + i*36
		if i > paragraphLeft { y += 36 }
		help := uiTextParagraphSpacingHelp
		if i >= paragraphLeft {
			help = uiTextParagraphIndentHelp
		}
		info := a.uiTextIconButton(label, idTextParagraphSpaceHelp+i, 16, y, 23)
		a.uiLabel(label, 45, y, 171, false)
		if i == paragraphLeft { y += 36 }
		field := a.edit(218, y-5, 90, false)
		p.paragraphFields[i] = field
		a.bindUIHelp(info, help)
		a.bindUIHelp(field, help)
		watchNavigationHover(info)
		paragraphHelp = append(paragraphHelp, propertyIconHelpItem{info, icons[i], help},
			propertyIconHelpItem{field, "", help})
	}
	for i, label := range [...]uiMessage{uiTextIndentLess, uiTextIndentMore} {
		button := a.uiTextIconButton(label, idTextIndentLess+i, 16+i*36, 1357, 32)
		p.indentSteps[i] = button
		icon := "i-indent_decrease"
		if i == 1 {
			icon = "i-indent_increase"
		}
		watchNavigationHover(button)
		a.bindUIHelp(button, label)
		paragraphHelp = append(paragraphHelp, propertyIconHelpItem{button, icon, label})
	}
	a.addPropertyIconHelpRow(1472, uiTextParagraphSpacingHelp, paragraphHelp)
	// All typography controls share the existing owner-draw hover state.
	for _, handle := range []uintptr{p.regular, p.bold, p.italic, p.underline, p.strike, p.smallCaps, p.superscript, p.subscript, p.copy, p.replaceFace, p.redact, p.ocr} {
		watchNavigationHover(handle)
	}
	for _, handle := range p.alignments {
		watchNavigationHover(handle)
	}
	for _, handle := range p.typography {
		watchNavigationHover(handle)
	}
	a.installInlineSteps()
	a.syncTextSelectionModes()
}

func (a *app) syncTextSelectionModes() {
	p := &a.textTool
	for i, h := range p.modes {
		if h != 0 {
			checked := i == p.mode || i == textLasso && p.mode == textCrossing
			if i == textObject {
				checked = a.canvasTextCursor && (p.mode == textObject || p.mode == textBlock)
			}
			a.setChecked(h, checked)
		}
	}
	a.updatePolygonButton(p.modes[textLasso], p.mode == textCrossing, uiTextLassoSelection)
	detail := uiIconHelpTextLasso
	if p.mode == textCrossing { detail = uiIconHelpTextCrossing }
	a.updatePropertyIconHelpItem(p.modes[textLasso], "", detail)
	a.refreshPropertyIconHelp()
	if len(a.commandBar.controls) != 0 {
		a.updateCommandBar()
	}
}

func (v *documentView) lastDraftIs(action string) bool {
	return len(v.history) > 0 && v.history[len(v.history)-1].draftAction == action
}

func (a *app) clearTextSelection() {
	p := &a.textTool
	if p.modes[0] == 0 {
		return
	}
	p.model, p.flow = nil, textFlow{}
	a.clearInlineFrames()
	p.pick = textSelection{}
	a.view.nativeText.next = textSelection{}
	a.view.nativeText.flight = textSelection{}
	controls := []uintptr{p.original, p.size, p.width, p.leading, p.tracking, p.baselineShift, p.charScale, p.wordSpace, p.report}
	for _, control := range append(controls, p.paragraphFields[:]...) {
		setText(control, "")
	}
	for _, option := range []uintptr{p.bold, p.italic, p.underline, p.strike, p.smallCaps} {
		a.setChecked(option, false)
	}
	a.setInlineScriptChecks(scriptNormal)
	a.updateTextActions()
	a.syncLayerSelection()
	a.view.invalidateCanvas()
}

func (a *app) updateTextActions() {
	p := &a.textTool
	if p.modes[0] == 0 {
		return
	}
	ready := !a.busy && a.view.ready()
	valid := ready && p.pick.generation == a.view.generation && p.pick.source != 0
	frame := a.inlineCurrent()
	hasText := valid && (p.flow.text != "" || frame != nil && frame.newBounds != nil && a.inlineValue() != "")
	edit := valid && frame != nil && frame.editable
	if p.inline.handle != 0 {
		sendMessage.Call(p.inline.handle, 0x00cf, uintptr(boolFlag(!edit)), 0)
	}
	textControls := []uintptr{p.font, p.size, p.width, p.leading, p.tracking, p.baselineShift, p.charScale, p.charScalePresets, p.wordSpace,
		p.regular, p.bold, p.italic, p.underline, p.strike, p.inkButton}
	for _, h := range append(textControls, p.paragraphFields[:]...) {
		setEnabled(h, edit)
	}
	for _, h := range p.indentSteps {
		setEnabled(h, edit)
	}
	setEnabled(p.superscript, edit)
	setEnabled(p.subscript, edit)
	setEnabled(p.smallCaps, edit)
	for _, h := range p.typography {
		setEnabled(h, edit)
	}
	for _, h := range p.modes {
		if h != 0 {
			setEnabled(h, ready)
		}
	}
	for i, h := range p.alignments {
		setEnabled(h, edit)
		a.setChecked(h, i == p.alignment && edit)
	}
	a.setChecked(p.regular, edit && p.inline.mixedFormat&(inlineBold|inlineItalic) == 0 &&
		!a.checked(p.bold) && !a.checked(p.italic))
	setEnabled(p.copy, hasText)
	setEnabled(p.ocr, valid && p.model != nil && p.pick.mode != textFrame && !hasText && p.pick.region())
	setEnabled(p.swapPriority, ready && !a.readOnly && a.activeTab!=nil)
	setEnabled(p.redact, hasText && p.model != nil && !a.readOnly)
	setEnabled(p.replaceFace, ready && !a.readOnly && a.activeTab!=nil)
	if !a.busy {
		mask:=contextActionMask([]uintptr{p.copy,p.ocr})
		if mask!=p.actionMask {
			p.actionMask=mask
			if a.detailsTab()==idTextTab {a.layoutPanel()}
		}
	}
	a.refreshPropertyIconHelp()
}

func (a *app) textCommand(id, notification int) bool {
	if a.mode != idTextTab {
		return false
	}
	if id == idTextFont && notification == 1 && !a.textTool.inline.loading {
		a.changeInlineCharacters(inlineFace)
		a.finishInlineLayout(0)
		// The native selection already has its new face. Keep the PDF runs
		// and queued render, but don't cover the editor with the previous
		// face while the reader is busy.
		a.releaseMetricPreview()
		a.focusInlineEditor()
		return true
	}
	if notification != 0 {
		return false
	}
	if id==idTextChooseInk { a.chooseTextInk(); return true }
	if id == idTextBaselineHelp || id == idTextCharScaleHelp || id == idTextWordSpaceHelp {
		a.refreshPropertyIconHelp()
		return true
	}
	if id>=idTextMetricHelpFirst && id<idTextMetricHelpFirst+3 { a.refreshPropertyIconHelp(); return true }
	if id >= idTextParagraphSpaceHelp && id < idTextParagraphSpaceHelp+paragraphFieldCount {
		a.refreshPropertyIconHelp()
		return true
	}
	if id == idTextIndentLess || id == idTextIndentMore {
		if frame := a.inlineCurrent(); frame != nil && frame.editable && !a.busy && a.applyPendingParagraphSpacing(0) {
			delta := float64([2]int{-1, 1}[id-idTextIndentLess]) * a.inlineIndentStep()
			a.applyParagraphMetric(paragraphLeft, delta, true)
			a.focusInlineEditor()
		}
		return true
	}
	if a.typographyCommand(id) {
		return true
	}
	p := &a.textTool
	switch {
	case id >= idTextSelectObject && id <= idTextSelectLasso || id == idTextNewFrame:
		if a.saveInlineBeforeToolChange(func() { a.textCommand(id, notification) }) {
			return true
		}
		a.setHandTool(false)
		a.cancelCanvasSelections()
		previous := p.mode
		p.mode = id - idTextSelectObject
		if p.mode == textLasso && previous == textLasso {
			p.mode = textCrossing
		}
		if id == idTextNewFrame {
			p.mode = textFrame
		}
		p.explicitParagraph = p.mode == textBlock
		if p.mode < textRectangle {
			a.canvasTextCursor = true
		}
		a.cancelCanvasSelectionProbes()
		a.syncTextSelectionModes()
		a.view.invalidateOverlay(a.view.viewport)
	case id >= idTextAlignLeft && id <= idTextAlignJustify:
		p.inline.beginMetricPreview()
		p.alignment = id - idTextAlignLeft
		a.updateTextActions()
	default:
		switch id {
		case idTextRegular:
			a.setChecked(p.bold, false)
			a.setChecked(p.italic, false)
			a.updateTextActions()
		case idTextBold, idTextItalic, idTextUnderline, idTextStrike, idTextSmallCaps:
			control := map[int]uintptr{idTextBold: p.bold, idTextItalic: p.italic, idTextUnderline: p.underline,
				idTextStrike: p.strike, idTextSmallCaps: p.smallCaps}[id]
			a.setChecked(control, !a.checked(control))
			a.updateTextActions()
		case idTextSuperscript, idTextSubscript:
			script, control := scriptSuper, p.superscript
			if id == idTextSubscript {
				script, control = scriptSub, p.subscript
			}
			if a.checked(control) {
				script = scriptNormal
			}
			a.setInlineScriptChecks(script)
		case idTextCopy:
			a.copyTextSelection()
		case idRedactionPreview:
			a.previewRedaction()
			return true
		case idPanelReplaceFace:
			if !a.busy && !a.readOnly && a.view.ready() {
				if a.inlineDirty() { notice(a.window,a.uiText("win32.swap.dirty"),0x30); return true }
				if a.showFontPickerAt(a.choices[p.font],p.replaceFace) { a.toggleFaceCheck() }
				return true
			}
		case idTextOCR:
			a.startTextOCR()
		default:
			return false
		}
	}
	switch id {
	case idTextRegular:
		a.changeInlineCharacters(inlineBold | inlineItalic)
	case idTextBold:
		a.changeInlineCharacters(inlineBold)
	case idTextItalic:
		a.changeInlineCharacters(inlineItalic)
	case idTextUnderline:
		a.changeInlineCharacters(inlineLine)
	case idTextStrike:
		a.changeInlineCharacters(inlineStrike)
	case idTextSmallCaps:
		a.changeInlineCharacters(inlineSmallCaps)
	case idTextSuperscript, idTextSubscript:
		a.changeInlineCharacters(inlineScript)
	case idTextAlignLeft, idTextAlignCenter, idTextAlignRight, idTextAlignJustify:
		p.inline.loading = true
		a.formatInlineParagraph(a.inlineStyle())
		p.inline.loading = false
	}
	a.layoutInlineEditor()
	a.view.invalidateCanvas()
	switch id {
	case idTextRegular, idTextBold, idTextItalic, idTextUnderline, idTextStrike, idTextSmallCaps, idTextSuperscript, idTextSubscript,
		idTextAlignLeft, idTextAlignCenter, idTextAlignRight, idTextAlignJustify:
		a.focusInlineEditor()
	}
	return true
}

func (a *app) focusInlineEditor() {
	if e := &a.textTool.inline; e.visible && !a.busy {
		setFocus.Call(e.handle)
	}
}

func normalizedTextPoint(area rect, x, y int32) textPoint {
	return textPoint{
		float64(x-area.left) / float64(area.right-area.left),
		float64(y-area.top) / float64(area.bottom-area.top),
	}
}

func (v *documentView) textSheetAt(x, y int32, source int) (rect, int) {
	_, h := v.viewportSize()
	for _, page := range v.spread.visible(v.scrollY, h) {
		number := v.order[page.index]
		area := v.pageBounds(page)
		if number == source || source == 0 && contains(area, x, y) {
			return area, number
		}
	}
	return rect{}, 0
}

func (v *documentView) textAt(x, y int32) textSelection {
	if !contains(v.viewport, x, y) {
		return textSelection{}
	}
	area, source := v.textSheetAt(x, y, 0)
	if source == 0 {
		return textSelection{}
	}
	padding := float64(v.app.scale(3))
	pick := v.canvasPick()
	pick.source, pick.point = source, normalizedTextPoint(area, x, y)
	pick.tolerance = textPoint{padding / float64(area.right-area.left), padding / float64(area.bottom-area.top)}
	return pick
}

func (v *documentView) canvasPick() textSelection {
	return textSelection{generation: v.generation, tool: v.app.mode, mode: v.app.textTool.mode,
		change: canvasSelectionChange(), box: v.box()}
}

func (a *app) textKey(msg *winMessage) bool {
	if a.mode != idTextTab || a.full || a.busy || msg.wParam != 0x1b || a.textTool.pick.source == 0 {
		return false
	}
	if frame := a.inlineCurrent(); frame != nil && frame.newBounds != nil {
		return true
	}
	previous := a.view.captureCanvasSelection()
	if !a.saveInlineBefore(a.clearTextSelection) {
		a.clearTextSelection()
		a.view.rememberCanvasSelection(&previous)
	}
	return true
}

func (a *app) selectText(pick textSelection) {
	a.view.dispatchCanvasSelection(pick)
}

func formatTextNumber(value float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(value, 'f', 2, 64), ".", ",")
}

func readTextNumber(control uintptr, low, high float64) (float64, bool) {
	value, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(getText(control)), ",", "."), 64)
	return value, err == nil && value >= low && value <= high
}

func (a *app) startTextEdit() {
	p, v := &a.textTool, a.view
	e, frame := &p.inline, a.inlineCurrent()
	if a.busy || frame == nil || !frame.editable || p.model == nil || p.pick.generation != v.generation {
		return
	}
	if e.layoutPosted && e.layoutControl != 0 {
		a.finishInlineLayout(e.layoutControl)
	}
	style := a.inlineStyle()
	_, trackingOK := a.inlineMetric(p.tracking, inlineTracking, -72, 72, e.initialStyle.tracking)
	if _, ok := a.inlineMetric(p.baselineShift, inlineBaseline, -baselineShiftLimit, baselineShiftLimit, 0); !ok {
		a.reportUI(uiTextInvalidBaselineShift)
		return
	}
	if _, ok := a.inlineMetric(p.charScale, inlineCharScale, minCharScale, maxCharScale, 100); !ok {
		a.reportUI(uiTextInvalidCharScale)
		return
	}
	if !a.applyPendingWordSpace() || !a.applyPendingParagraphSpacing(0) {
		return
	}
	if style.size <= 0 || e.fixedWidth && style.width <= 0 || style.leading <= 0 || !trackingOK {
		a.reportUI(uiInvalidTextMetrics)
		return
	}
	a.layoutInlineEditor()
	if !a.inlineDirty() {
		return
	}
	req := v.request("text_edit")
	req.View.Page = p.pick.source
	req.TextEdit = a.inlineBlockRequest(frame, style)
	a.runDocumentDraft(req, "Upravuji text v otevřené kartě…", p.report)
}

func (a *app) inlineBlockRequest(frame *inlineTextFrame, style inlineTextStyle) *textEditRequest {
	p, e := &a.textTool, &a.textTool.inline
	b := e.bounds
	top := textPoint{b[0] / p.dim[0], b[1] / p.dim[1]}
	baseline := e.firstBaseline - b[1]
	if frame.newBounds != nil {
		baseline = .9 * style.size
	} else if saved := frame.stored; saved != nil && len(saved.ParagraphSpacing) != 0 && saved.Rotation == float64(p.rotation) {
		anchor := pdfPointToText(saved.Origin, p.model.Boxes[p.pick.box], p.rotation)
		baseline = anchor[1]*p.dim[1] + saved.BaselineOffset - b[1]
	}
	content := a.inlineValue()
	block := textBlockEdit{Text: content, Runs: a.inlineRuns(content), Wrap: e.fixedWidth,
		Align: textAlignments[style.alignment], Width: b[2] - b[0], Height: p.dim[1] - b[1],
		Leading: style.leading, Tracking: style.tracking, Baseline: &baseline,
		Origin: textPointToPDF(top, p.model.Boxes[p.pick.box], p.rotation), Rotation: float64(p.rotation),
		ParagraphSpacing: a.inlineParagraphSpacing(content)}
	if style.leading == e.initialStyle.leading && !e.fixedWidth {
		for _, group := range frame.flow.paragraphs {
			for _, line := range group {
				left := 0.
				if style.alignment == e.initialStyle.alignment && style.alignment == 0 {
					first := line.glyphs[0]
					for _, glyph := range line.glyphs {
						if strings.TrimSpace(glyph.text) != "" {
							first = glyph
							break
						}
					}
					run := p.model.Objects[first.run]
					origin := run.lineOrigin(run.Glyphs[first.index].Origin)
					left = pdfPointToText(origin, p.model.Boxes[p.pick.box], p.rotation)[0]*p.dim[0] - b[0]
					if saved := frame.stored; saved != nil {
						paragraph := run.Block.Paragraph
						if paragraph >= 0 && paragraph < len(saved.ParagraphSpacing) {
							layout := saved.ParagraphSpacing[paragraph]
							left -= layout.Left + layout.First
						}
					}
				}
				rowBaseline := line.baseline - b[1]
				if saved := frame.stored; saved != nil {
					run := p.model.Objects[line.glyphs[0].run]
					rowBaseline -= saved.paragraphOffset(run.Block.Paragraph)
				}
				block.Lines = append(block.Lines, textPoint{left, rowBaseline})
			}
		}
	}
	// A new point or paragraph frame has no source glyphs. Keep its page axes.
	if frame.newBounds == nil {
		a.anchorFaceChange(&block)
		a.preserveInlineGeometry(frame, &block)
		block.Selection = a.inlineGlyphSelection(frame)
	}
	// RichEdit's face field is limited to 31 UTF-16 units. Resolve our
	// private screen names only at the PDF boundary, never in editor history.
	block.Runs = slices.Clone(block.Runs)
	for i:=range block.Runs { block.Runs[i].Font=p.catalog.pdfName(block.Runs[i].Font) }
	return &textEditRequest{Font: p.catalog.pdfName(style.font), Size: style.size, Insert: frame.newBounds != nil,
		Bold: style.bold, Italic: style.italic, Underline: style.underline, Block: block}
}

func (a *app) inlineGlyphSelection(frame *inlineTextFrame) []glyphSelection {
	return glyphSelectionFor(a.textTool.model, frame.flow.glyphs())
}

func glyphSelectionFor(model *textPage, glyphs []layoutGlyph) []glyphSelection {
	var selection []glyphSelection
	indexed := map[int]int{}
	for _, glyph := range glyphs {
		token := model.Objects[glyph.run].BlockToken
		index, found := indexed[token]
		if !found {
			index = len(selection)
			indexed[token] = index
			selection = append(selection, glyphSelection{Token: token})
		}
		selection[index].Glyphs = append(selection[index].Glyphs, glyph.index)
	}
	return selection
}

func (a *app) startTextOCR() {
	p, v := &a.textTool, a.view
	if a.busy || p.model == nil || p.pick.generation != v.generation || p.flow.text != "" ||
		p.pick.mode == textFrame || !p.pick.region() {
		return
	}
	position := slices.Index(v.order, p.pick.source)
	if position < 0 {
		return
	}
	box := p.model.Boxes[p.pick.box]
	req := v.request("ocr")
	req.View.Pages = []int{position + 1}
	req.OCRLanguage = [...]string{"ces+eng", "ces", "eng"}[max(0, comboIndex(a.ocr.language))]
	for _, point := range p.pick.polygon {
		req.OCRRegion = append(req.OCRRegion, textPointToPDF(point, box, p.rotation))
	}
	a.runDocumentDraft(req, "Rozpoznávám vybranou oblast…", p.report)
}

func (a *app) paintTextSelection(dc uintptr, source int, area rect) {
	p := &a.textTool
	v := a.view
	if a.full || v.proofMode() || p.pick.source != source || p.pick.generation != v.generation || p.pick.box != v.box() {
		return
	}
	if a.mode != idTextTab {
		paintTextSelectionTint(dc, area, layoutText(a.canvasTextGlyphs()).selectionHighlightBounds(), p.dim)
		return
	}
	if p.flow.text == "" && p.pick.mode != textFrame {
		a.drawSelectionRegion(dc, area, p.pick)
	}
	a.paintInlineFrames(dc, area)
}

func screenTextPoint(area rect, pos textPoint) point {
	return point{area.left + int32(pos[0]*float64(area.right-area.left)),
		area.top + int32(pos[1]*float64(area.bottom-area.top))}
}

func drawTextOutline(dc uintptr, area rect, polygon []textPoint, closed bool) {
	if len(polygon) < 2 {
		return
	}
	vertices := make([]point, 0, len(polygon)+1)
	for _, pos := range polygon {
		vertices = append(vertices, screenTextPoint(area, pos))
	}
	if closed {
		vertices = append(vertices, vertices[0])
	}
	drawScreenOutline(dc, vertices)
}

func drawScreenOutline(dc uintptr, vertices []point) {
	if len(vertices) >= 2 {
		gdi32.NewProc("Polyline").Call(dc, uintptr(unsafe.Pointer(&vertices[0])), uintptr(len(vertices)))
	}
}
