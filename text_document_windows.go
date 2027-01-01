package main

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
)

type textGlyph struct {
	Text   string
	Bounds searchRect
	Origin textPoint
}

type storedTextBlock struct {
	ID, Row, Paragraph       int
	Width, Leading, Tracking float64
	Alignment                int
	Rotation                 float64
	Origin                   textPoint
	WordWrap                 bool `json:"word_wrap"`
	FixedWidth               bool `json:"fixed_width"`
	SpaceAfter               bool `json:"space_after"`
	BaselineOffset           float64 `json:"baseline_offset"`
	ParagraphSpacing         []paragraphLayout `json:"paragraph_spacing"`
}

func (block *storedTextBlock) reopensRows() bool {
	return block.FixedWidth || len(block.ParagraphSpacing) != 0
}

func (block *storedTextBlock) edgeParagraphBreaks(paragraph int, trailing bool) string {
	count := len(block.ParagraphSpacing)
	if paragraph < 0 || paragraph >= count {
		return ""
	}
	if trailing {
		paragraph = count - 1 - paragraph
	}
	return strings.Repeat("\n", paragraph)
}

func (block *storedTextBlock) paragraphOffset(paragraph int) float64 {
	if paragraph < 0 || paragraph >= len(block.ParagraphSpacing) {
		return 0
	}
	offset := block.ParagraphSpacing[paragraph].Before
	for _, prior := range block.ParagraphSpacing[:paragraph] {
		offset += prior.Before + prior.After
	}
	return offset
}

type textRun struct {
 SelectionGroup int `json:"selection_group"`
	GroupOwner int `json:"group_owner"`
	BlockToken              int `json:"block_token"`
	Editable                bool
	WholeRunOnly            bool `json:"whole_run_only"`
	Font, Face              string
	Family                  int
	Text                    string
	Block                   *storedTextBlock
	Fill                    [3]uint8
	Size, Tracking          float64
	Matrix                  [6]float64
	Bold, Italic, Underline, Strike bool
	Script                   textScript
	ScriptRise               float64 `json:"script_rise"`
	BaselineShift            float64 `json:"baseline_shift"`
	HorizontalScale          float64 `json:"horizontal_scale"`
    Geometry                 *textPoint
    FaceStretch              float64 `json:"face_stretch"`
	WordSpace                float64 `json:"word_spacing"`
	BaseSize                 float64 `json:"base_size"`
	SmallCaps                bool `json:"small_caps"`
	Glyphs                  []textGlyph
}

func (run textRun) nominalSize() float64 {
	size := run.Size
	if run.BaseSize > 0 {
		size = run.BaseSize
	}
	return size * run.sizeFactor()
}

func (run textRun) sizeFactor() float64 {
	m := run.Matrix
	if horizontal := math.Hypot(m[0], m[1]); horizontal > 0 && (run.Block != nil || run.BaseSize > 0 || run.Geometry != nil) {
		// In our frames the italic shear does not change the point size.
		return math.Abs(m[0]*m[3]-m[1]*m[2]) / horizontal
	}
	return math.Hypot(m[2], m[3])
}

func (run textRun) angle() float64 {
	return math.Mod(math.Atan2(run.Matrix[1], run.Matrix[0])*180/math.Pi+360, 360)
}

func (run textRun) lineOrigin(origin textPoint) textPoint {
	rise := run.ScriptRise + run.BaselineShift
	if rise == 0 {
		return origin
	}
	return textPoint{origin[0] - run.Matrix[2]*rise, origin[1] - run.Matrix[3]*rise}
}

type textPage struct {
	Objects  []textRun
	Fonts    map[string]documentFont
	Boxes    map[string]searchRect
	Rotation int
	Unit float64
}

type glyphSelection struct {
	Token  int   `json:"token"`
	Glyphs []int `json:"glyphs"`
}

type textBlockEdit struct {
	Text      string           `json:"text"`
	Align     string           `json:"align"`
	Width     float64          `json:"width"`
	Height    float64          `json:"height"`
	Leading   float64          `json:"leading"`
	Tracking  float64          `json:"tracking"`
	Baseline  *float64         `json:"baseline_offset,omitempty"`
	Origin    textPoint        `json:"origin"`
	Rotation  float64          `json:"rotation"`
    GeometryStretch float64   `json:"geometry_stretch,omitempty"`
    GeometryShear float64     `json:"geometry_shear,omitempty"`
	Runs      []inlineTextRun  `json:"runs,omitempty"`
	SourceSteps [][]float64 `json:"source_steps,omitempty"`
	Lines     []textPoint      `json:"original_lines,omitempty"`
	Wrap      bool             `json:"wrap,omitempty"`
	Selection []glyphSelection `json:"selection"`
	ParagraphSpacing []paragraphLayout `json:"paragraph_spacing,omitempty"`
}

type textEditRequest struct {
	Font      string        `json:"font"`
	Size      float64       `json:"size"`
	Bold      bool          `json:"bold"`
	Italic    bool          `json:"italic"`
	Underline bool          `json:"underline"`
	Insert    bool          `json:"insert,omitempty"`
	Block     textBlockEdit `json:"block"`
}

type textProbeState struct {
 snapFlight,snapAttempt,snapGeneration int
	model              *textPage
	source, generation int
	next, flight       textSelection
}

func (v *documentView) nativeTextGeometry(model *textPage, pick textSelection) ([]layoutGlyph, textPoint, int) {
	box, dim, rotation := v.nativeTextPageGeometry(model, pick)
	if dim[0] <= 0 || dim[1] <= 0 {
		return nil, dim, rotation
	}
	var glyphs []layoutGlyph
	for i, run := range model.Objects {
		em := max(1., run.nominalSize())
		for j, glyph := range run.Glyphs {
			if b, ok := searchDisplayRect(glyph.Bounds, box, rotation); ok {
				baseline := pdfPointToText(run.lineOrigin(glyph.Origin), box, rotation)[1] * dim[1]
				glyphs = append(glyphs, layoutGlyph{i, j, glyph.Text,
					searchRect{b[0] * dim[0], b[1] * dim[1], b[2] * dim[0], b[3] * dim[1]}, baseline, em})
			}
		}
	}
	return glyphs, dim, rotation
}

func (v *documentView) nativeTextPageGeometry(model *textPage, pick textSelection) (searchRect, textPoint, int) {
	box := model.Boxes[pick.box]
	rotation := (model.Rotation + v.rotations[pick.source-1] + 360) % 360
	dim := textPoint{box[2] - box[0], box[3] - box[1]}
	if rotation%180 != 0 {
		dim[0], dim[1] = dim[1], dim[0]
	}
	return box, dim, rotation
}

func (v *documentView) requestNativeText(pick textSelection) {
	p := &v.nativeText
	if p.model != nil && p.source == pick.source && p.generation == pick.generation {
		p.next, p.flight = textSelection{}, textSelection{}
		v.app.matchTextSelection(v, p.model, pick)
		return
	}
	p.next = pick
	v.schedule()
}

func (v *documentView) scheduleNativeText() bool {
	p := &v.nativeText
	pick := p.next
	if pick.source==0{return v.scheduleBaselineProbe()}
 if v.app.busy {
		return false
	}
	p.next = textSelection{}
	if pick.generation != v.generation || pick.tool != v.app.mode {
		return false
	}
	p.flight = pick
	req := v.request("text_probe")
	req.View.Page = pick.source
	v.launch(req, 0, 0, false, nil)
	return true
}

func (v *documentView) finishNativeText(job readerJob) {
	p := &v.nativeText
	if p.snapFlight!=0{
  source:=p.snapFlight
  p.snapFlight=0
  if job.generation==v.generation&&p.snapGeneration==v.generation&&job.result.Status=="ok"&&job.result.View!=nil&&job.result.View.TextPage!=nil{
   p.model,p.source,p.generation=job.result.View.TextPage,source,v.generation
  }
  return
 }
 pick := p.flight
	p.flight = textSelection{}
	if job.generation != v.generation || pick.generation != v.generation || pick.source == 0 {
		return
	}
	if p.next.source != 0 {
		if p.next.source != pick.source || p.next.generation != pick.generation {
			return
		}
		pick, p.next = p.next, textSelection{}
	}
	if job.result.Status != "ok" || job.result.View == nil || job.result.View.TextPage == nil {
		if v.app.readOnly { return }
            if pick.moved != nil {
                v.cancelCanvasSelectionProbe()
                return
            }
		if pick.combined {
			v.failCanvasRegion()
			return
		}
		if pick.inventory.text != 0 {
			v.app.reportStatus(v.app.uiText(uiLayerItemUnavailable))
			return
		}
		if pick.automatic && !pick.region() {
			pick.insertPoint = false
			v.requestObjects(pick)
		}
		if !pick.automatic && v.app.mode == idTextTab {
			v.app.report(job.result.Message)
		}
		return
	}
	p.model, p.source, p.generation = job.result.View.TextPage, pick.source, pick.generation
	v.app.matchTextSelection(v, p.model, pick)
}

func (a *app) matchTextSelection(v *documentView, model *textPage, pick textSelection) {
	if pick.tool != a.mode || pick.generation != v.generation {
		return
	}
	if a.readOnly {
		glyphs, dim, rotation := v.nativeTextGeometry(model, pick)
		if dim[0] <= 0 || dim[1] <= 0 { return }
		if pick.region() {
			v.setReadingSelection(pick, layoutText(glyphsInRegion(glyphs, dim, pick)), dim)
		} else {
			flow, _ := textAtPoint(model, glyphs, dim, rotation, pick)
			v.setReadingSelection(pick, flow, dim)
		}
		return
	}
    if pick.moved != nil {
        if len(pick.moved.ObjectTokens) != 0 {
            v.regionText = model
            v.requestObjects(pick)
        } else {
            v.finishCanvasNudge(pick, model, nil)
        }
        return
    }
	if pick.combined {
		v.regionText = model
		v.requestObjects(pick)
		return
	}
	if pick.mode == textFrame && pick.region() {
		a.openNewText(v, model, pick)
		return
	}
	glyphs, dim, rotation := v.nativeTextGeometry(model, pick)
	var flow textFlow
	var stored *storedTextBlock
	if resume := pick.resumeRange; resume != nil {
		flow, stored = storedBlockFlow(model, glyphs, resume.block, rotation)
		if stored != nil {
			pick.resumeRange = nil
			a.applyTextSelection(v, model, pick, flow, stored, dim, rotation)
			if a.inlineValue() == resume.content {
				selectInline(a.textTool.inline.handle, resume.start, resume.end)
				a.syncInlineControls(0)
			}
		}
		return
	}
	if pick.inventory.text != 0 {
		flow = layoutText(model.glyphsForInventory(glyphs, pick.inventory.text))
		if flow.text == "" {
			a.reportStatus(a.uiText(uiLayerItemUnavailable))
			return
		}
	} else if pick.region() && dim[0] > 0 && dim[1] > 0 {
		flow = layoutText(glyphsInRegion(glyphs, dim, pick))
	} else {
		flow, stored = textAtPoint(model, glyphs, dim, rotation, pick)
	}
	if pick.inventory == (inventoryTarget{}) && !pick.region() && (stored == nil || !a.canvasTextCursor) {
		if owner := model.hitGroup(glyphs, dim, pick); owner > 0 {
			pick.inventory = inventoryTarget{object: owner}
			pick.insertPoint, pick.caretGesture = false, false
			v.requestObjects(pick)
			return
		}
	}
	if flow.text != "" {
		pick.insertPoint = false
	}
	p := &a.textTool
	if pick.automatic {
		allowEmptyArea := pick.region() && (pick.tool == idOCRTab || pick.tool == idTextTab)
		if flow.text == "" && !allowEmptyArea || a.busy {
			if !a.busy && !pick.region() {
				v.requestObjects(pick)
			}
			return
		}
		oldBox, oldTool := pick.box, a.mode
		var activated bool
		pick, activated = a.activateSelection(v, pick, idTextTab, model.Boxes, rotation)
		if !activated {
			return
		}
		v = a.view
		if pick.caretGesture {
			a.canvasTextCursor=true
			p.mode=textObject
			p.explicitParagraph=false
			a.syncTextSelectionModes()
		}
		if oldTool != idTextTab || pick.mode == textBlock {
			if oldTool != idTextTab {
				p.explicitParagraph = false
			}
			p.mode = pick.mode
			a.syncTextSelectionModes()
		}
		v.nativeText.model, v.nativeText.source, v.nativeText.generation = model, pick.source, pick.generation
		if oldBox != pick.box {
			pick.automatic = false
			a.matchTextSelection(v, model, pick)
			return
		}
	}
	if pick.change != replaceSelection {
		var previous []layoutGlyph
		if p.model == model && p.pick.source == pick.source && p.pick.generation == pick.generation && p.pick.box == pick.box {
			previous = p.flow.glyphs()
		}
		glyphs := combineSelection(previous, flow.glyphs(), pick.change, glyphKey)
		flow, stored = layoutText(glyphs), nil
	}
	a.applyTextSelection(v, model, pick, flow, stored, dim, rotation)
}

func (model *textPage) glyphsForInventory(glyphs []layoutGlyph, token int) []layoutGlyph {
	return slices.DeleteFunc(glyphs, func(glyph layoutGlyph) bool {
		return model.Objects[glyph.run].SelectionGroup != 0 || model.Objects[glyph.run].BlockToken != token
	})
}

func hitTextGlyph(glyphs []layoutGlyph, dim textPoint, pick textSelection) int {
	bounds := make([]searchRect, len(glyphs))
	for i, g := range glyphs {
		bounds[i] = g.bounds
	}
	return textHit(bounds, textPoint{pick.point[0] * dim[0], pick.point[1] * dim[1]},
		textPoint{pick.tolerance[0] * dim[0], pick.tolerance[1] * dim[1]})
}

func (model *textPage) hitGroup(glyphs []layoutGlyph, dim textPoint, pick textSelection) int {
	if hit := hitTextGlyph(glyphs, dim, pick); hit >= 0 {
		return model.Objects[glyphs[hit].run].SelectionGroup
	}
	return 0
}

func textAtPoint(model *textPage, glyphs []layoutGlyph, dim textPoint, rotation int, pick textSelection) (textFlow, *storedTextBlock) {
	hit := hitTextGlyph(glyphs, dim, pick)
	if hit < 0 {
		return textFlow{}, nil
	}
	seed := glyphs[hit]
	run := model.Objects[seed.run]
	if block := run.Block; block != nil {
		return storedBlockFlow(model, glyphs, block.ID, rotation)
	}
	if math.Abs(math.Remainder(run.angle()-float64(rotation), 360)) > .01 {
		line := textLine{baseline: seed.baseline, em: seed.em}
		var value strings.Builder
		for _, glyph := range glyphs {
			if glyph.run == seed.run {
				line.glyphs = append(line.glyphs, glyph)
				line.bounds = mergeTextBounds(line.bounds, glyph.bounds)
				value.WriteString(glyph.text)
			}
		}
		return textFlow{text: value.String(), bounds: line.bounds, paragraphs: [][]textLine{{line}}}, nil
	}
	// A point edit must not acquire the baseline of a nearby title just
	// because both rows share a margin. Stored blocks were resolved above.
	if pick.paragraphRequested || pick.mode == textBlock && !pick.automatic && !pick.caretGesture {
		return paragraphOrCellAt(glyphs, seed, pick.paragraphRequested), nil
	}
	// One PDF show instruction can cover several columns. Pick the connected
	// text at the pointer, including neighboring word runs.
	return textLineAt(glyphs, seed), nil
}

func (a *app) applyTextSelection(v *documentView, model *textPage, pick textSelection, flow textFlow, stored *storedTextBlock, dim textPoint, rotation int) {
	p := &a.textTool
	previous := pick.history
	pick.history = nil
	p.model, p.pick, p.flow, p.dim, p.rotation = model, pick, flow, dim, rotation
	setText(p.original, "")
	setText(p.report, "")
	a.setInlineFrames(flow, stored, pick)
	if flow.text == "" {
		message := "Vyberte text nebo vyznačte oblast pro OCR."
		if len(pick.polygon) >= 3 {
			message = "V oblasti není textová vrstva. Použijte OCR výběru pro sken nebo křivky."
		}
		setText(p.report, message)
	} else if len(p.inline.frames) > 1 {
		setText(p.report, "Pište přímo do textu. Kliknutím můžete přejít do další části výběru.")
	} else if frame := a.inlineCurrent(); frame != nil && !frame.editable {
		setText(p.report, "Tento výběr lze zkopírovat. Zkuste vybrat celý textový objekt nebo užší oblast.")
	}

	a.updateTextActions()
	v.rememberCanvasSelection(previous)
	v.invalidateCanvas()
}

func storedBlockFlow(model *textPage, glyphs []layoutGlyph, group, rotation int) (textFlow, *storedTextBlock) {
	selected := slices.DeleteFunc(glyphs, func(g layoutGlyph) bool {
		block := model.Objects[g.run].Block
		return block == nil || block.ID != group
	})
	counts := make(map[int]int)
	for _, g := range selected {
		counts[g.run]++
	}
	var runs []textRun
	for index, run := range model.Objects {
		if run.Block == nil || run.Block.ID != group {
			continue
		}
		if counts[index] != len(run.Glyphs) {
			return layoutText(selected), nil
		}
		runs = append(runs, run)
	}
	if len(runs) > 0 && len(selected) > 0 && (runs[0].Block.reopensRows() || runs[0].Block.Rotation != float64(rotation)) {
		return storedFrameLayout(model, selected, runs[0].Block), runs[0].Block
	}
	flow := layoutText(selected)
	if len(runs) == 0 || len(flow.paragraphs) == 0 {
		return flow, nil
	}
	slices.SortStableFunc(runs, func(a, b textRun) int {
		if a.Block.Row < b.Block.Row {
			return -1
		}
		if a.Block.Row > b.Block.Row {
			return 1
		}
		return 0
	})
	var text strings.Builder
	for i, run := range runs {
		if i > 0 {
			previous := runs[i-1].Block
			if newlines := min(64, run.Block.Paragraph-previous.Paragraph); newlines > 0 {
				text.WriteString(strings.Repeat("\n", newlines))
			} else if run.Block.Row != previous.Row && (previous.WordWrap || run.Block.Row != previous.Row+1) {
				text.WriteByte(' ')
			}
		}
		// Font fallback can produce several text operators on one row.
		// Preserve spaces belonging to the fragment before joining them.
		if i > 0 && run.Block.Row == runs[i-1].Block.Row {
			previousGlyphs := runs[i-1].Glyphs
			if len(previousGlyphs) > 0 && strings.TrimSpace(previousGlyphs[len(previousGlyphs)-1].Text) == "" {
				text.WriteByte(' ')
			} else if len(run.Glyphs) > 0 && strings.TrimSpace(run.Glyphs[0].Text) == "" {
				text.WriteByte(' ')
			}
		}
		text.WriteString(run.Text)
	}
	flow.text = text.String()
	return flow, runs[0].Block
}

// A saved frame's rows and paragraphs are known. Geometric detection can
// mistake a wide justified gap for the space between two columns.
func storedFrameLayout(model *textPage, glyphs []layoutGlyph, saved *storedTextBlock) textFlow {
	blockOf := func(g layoutGlyph) *storedTextBlock { return model.Objects[g.run].Block }
	slices.SortFunc(glyphs, func(a, b layoutGlyph) int {
		if rowA, rowB := blockOf(a).Row, blockOf(b).Row; rowA != rowB {
			return cmp.Compare(rowA, rowB)
		}
		if a.run != b.run {
			return cmp.Compare(a.run, b.run)
		}
		return cmp.Compare(a.index, b.index)
	})
	var flow textFlow
	var content strings.Builder
	content.WriteString(saved.edgeParagraphBreaks(blockOf(glyphs[0]).Paragraph, false))
	var previous *storedTextBlock
	var lastText string
	for _, glyph := range glyphs {
		block := blockOf(glyph)
		if previous == nil || block.Row != previous.Row {
			if previous == nil || block.Paragraph != previous.Paragraph {
				flow.paragraphs = append(flow.paragraphs, nil)
			}
			paragraph := &flow.paragraphs[len(flow.paragraphs)-1]
			*paragraph = append(*paragraph, textLine{baseline: glyph.baseline, em: glyph.em})
			if previous != nil {
				content.WriteString(savedFrameLineBreak(previous, block, lastText))
			}
		}
		paragraph := flow.paragraphs[len(flow.paragraphs)-1]
		line := &paragraph[len(paragraph)-1]
		line.glyphs = append(line.glyphs, glyph)
		line.bounds = mergeTextBounds(line.bounds, glyph.bounds)
		flow.bounds = mergeTextBounds(flow.bounds, glyph.bounds)
		content.WriteString(glyph.text)
		previous, lastText = block, glyph.text
	}
	content.WriteString(saved.edgeParagraphBreaks(previous.Paragraph, true))
	flow.text = content.String()
	return flow
}

func savedFrameLineBreak(previous, next *storedTextBlock, lastText string) string {
	if previous == nil || next == nil || next.ID != previous.ID {
		return "\n"
	}
	if count := min(256, next.Paragraph-previous.Paragraph); count > 0 {
		return strings.Repeat("\n", count)
	}
	if next.Row != previous.Row && previous.SpaceAfter && lastText != " " {
		return " "
	}
	return ""
}

// Match full words on the displayed line, not in isolated PDF text operators.
// Keep an internal apostrophe or hyphen only when there are word characters on
// both sides. A gap implied by positioning remains a boundary via writeGlyphLine.
var wholeWordPattern = regexp.MustCompile(`[\p{L}\p{M}\p{N}_]+(?:[-'’‐‑\x{00AD}][\p{L}\p{M}\p{N}_]+)*`)

func (v *documentView) wholeWordGlyphs(model *textPage, pick textSelection, selected []layoutGlyph) []layoutGlyph {
	if len(selected) == 0 || model == nil || pick.source < 1 || pick.source > len(v.rotations) {
		return nil
	}
	all, _, _ := v.nativeTextGeometry(model, pick)
	return expandSelectedWords(all, selected)
}

func expandSelectedWords(all, selected []layoutGlyph) []layoutGlyph {
	type glyphID struct{ run, index int }
	wanted := make(map[glyphID]bool, len(selected))
	for _, g := range selected {
		wanted[glyphID{g.run, g.index}] = true
	}
	// Preserve selected punctuation and spaces. Never infer a selection just from
	// matching text, which could target a second occurrence on the same line.
	chosen := slices.Clone(selected)
	added := make(map[glyphID]bool)
	for _, line := range glyphRows(all) {
		touches := false
		for _, g := range line.glyphs {
			if wanted[glyphID{g.run, g.index}] {
				touches = true
				break
			}
		}
		if !touches {
			continue
		}
		var glyphs []layoutGlyph
		var offsets []int
		content := writeGlyphLine(line, func(s string, g layoutGlyph) {
			for i := 0; i < len(s); i++ {
				offsets = append(offsets, len(glyphs))
			}
			glyphs = append(glyphs, g)
		})
		for _, span := range wholeWordPattern.FindAllStringIndex(content, -1) {
			group := glyphs[offsets[span[0]] : offsets[span[1]-1]+1]
			if !slices.ContainsFunc(group, func(g layoutGlyph) bool { return wanted[glyphID{g.run, g.index}] }) {
				continue
			}
			for _, g := range group {
				id := glyphID{g.run, g.index}
				if !wanted[id] && !added[id] {
					chosen = append(chosen, g)
					added[id] = true
				}
			}
		}
	}
	return chosen
}
