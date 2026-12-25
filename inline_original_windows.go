package main

import "math"

const wmInlineCommit = 0x801a

type inlineGlyphPosition struct {
	origin textPoint
	hasOrigin bool
	start, end, line int
	cell searchRect
	glyph            layoutGlyph
	original         bool
}

func (a *app) originalInlinePosition(x, y int32) int {
	p, e := &a.textTool, &a.textTool.inline
	e.clickedRun = nil
	e.caretAffinity = -1
	if e.oriented!=nil {return e.oriented.hit(e,x,y)}
	w, h := float64(e.pageArea.right-e.pageArea.left), float64(e.pageArea.bottom-e.pageArea.top)
	if w <= 0 || h <= 0 {
		return 0
	}
	docX := float64(x-e.pageArea.left) * p.dim[0] / w
	docY := float64(y-e.pageArea.top) * p.dim[1] / h
	result, hit, best := 0, -1, math.Inf(1)
	for _, glyph := range e.glyphPositions {
		box := glyph.glyph.bounds
		if glyph.cell[3] > glyph.cell[1] {
			box = glyph.cell
		}
		dy := max(0, box[1]-docY, docY-box[3])
		dx := max(0, box[0]-docX, docX-box[2])
		distance := dy*4 + dx
		if distance < best {
			best, result, hit = distance, glyph.start, glyph.start
			if docX > (box[0]+box[2])/2 {
				result = glyph.end
			}
		}
	}
	e.caretAffinity = hit
	// The two sides of a style boundary share a UTF-16 insertion offset.
	// Keep the glyph actually clicked, even if the caret lands after it.
	for i := range e.sourceRuns {
		run := &e.sourceRuns[i]
		if run.Start <= hit && hit < run.End {
			e.clickedRun, e.clickedOffset = e.wordStyle(hit, run), result
			break
		}
	}
	return result
}

func (a *app) paintOriginalInline(dc uintptr) {
	p, e := &a.textTool, &a.textTool.inline
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if focus == e.handle && e.handle != 0 {
		e.suppressNativeCaret()
	}
	start, end := inlineSelection(e.handle)
	var caret rect
	// The child DC already contains the original PDF pixels. Blend over
	// those pixels rather than replacing them or drawing an underline.
	color := selectionColor
	var marks []searchRect
	var run searchRect
	lastLine := -1
	for _,glyph:=range e.glyphPositions {
		box:=glyph.glyph.bounds
		if start==end && start>=glyph.start {
			if glyph.cell[3]>glyph.cell[1] {box=glyph.cell}
			x:=box[2]
			if start==glyph.start {x=box[0]}
			caret=a.sourceCaret(box,x)
			if start==e.clickedOffset && glyph.start==e.caretAffinity && start<=glyph.end {break}
		}
		if start!=end && start<glyph.end && end>glyph.start && box[2]>box[0] && box[3]>box[1] {
			if run[2]>run[0] && (glyph.line!=lastLine || box[0]>run[2]+.35) {
				marks=append(marks,run)
				run=searchRect{}
			}
			run=mergeTextBounds(run,box)
			lastLine=glyph.line
		}
	}
	if run[2]>run[0] {marks=append(marks,run)}
	localPage:=rect{e.pageArea.left-e.rect.left,e.pageArea.top-e.rect.top,e.pageArea.right-e.rect.left,e.pageArea.bottom-e.rect.top}
	paintTextSelectionTint(dc,localPage,marks,p.dim)

	if focus == e.handle && start == end && caret.bottom > caret.top {
		if e.showBlinkFrame(caret) {
			fillColor(dc, caret, color)
		}
	} else {
		e.stopCaretBlink()
	}
}

func (a *app) originalInlineMouse(message uint32, x, y int32) bool {
 e:=&a.textTool.inline
 if message==0x0215 || message==0x001f {e.mouseSelecting=false;return false}
 if e.oriented==nil && !e.pristine && len(e.rowStops)==0 {return false}
 switch message {
 case 0x0201,0x0203:
  offset:=a.inlineMouseOffset(x,y)
  now,_,_:=user32.NewProc("GetMessageTime").Call()
  delay,_,_:=user32.NewProc("GetDoubleClickTime").Call()
  shift:=keyDown(0x10)
  phase:=1
  if !shift {
   phase=e.clickSeries.advance(uint32(now),uint32(delay),int(x),int(y),max(2,a.scale(5)),message==0x0203)
  } else {e.clickSeries=inlineClickSeries{}}
  e.mousePhase=phase
  e.mouseSelecting=true
  if shift {
   left,right:=inlineSelection(e.handle)
   if e.mouseAnchor!=left && e.mouseAnchor!=right {e.mouseAnchor=left}
   selectInline(e.handle,min(e.mouseAnchor,offset),max(e.mouseAnchor,offset))
  } else {
   e.mouseAnchor=offset
   left,right:=inlineClickRange(a.inlineValue(),offset,phase)
   e.mouseRangeStart,e.mouseRangeEnd=left,right
   selectInline(e.handle,left,right)
  }
  setFocus.Call(e.handle)
  user32.NewProc("SetCapture").Call(e.handle)
  invalidate(e.handle)
  a.syncInlineControls(0)
  return true
 case 0x0200,0x0202:
  if e.mouseSelecting {
   offset:=a.inlineMouseOffset(x,y)
   left,right:=min(e.mouseAnchor,offset),max(e.mouseAnchor,offset)
   if e.mousePhase>1 {
	l,r:=inlineClickRange(a.inlineValue(),offset,e.mousePhase)
	left,right=min(e.mouseRangeStart,l),max(e.mouseRangeEnd,r)
   }
   selectInline(e.handle,left,right)
   if offset!=e.mouseAnchor && e.mousePhase<=1 {e.clickSeries=inlineClickSeries{}}
   if message==0x0202 {
	e.mouseSelecting=false
	user32.NewProc("ReleaseCapture").Call()
   }
   invalidate(e.handle)
   a.syncInlineControls(0)
   return true
  }
 }
 return false
}

func (a *app) textSettingsFocus(handle uintptr) bool {
	if handle == a.textTool.inline.handle {
		return true
	}
	for _, id := range []int{idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso} {
		if button := a.headerControl(id); button != 0 && handle == button {
			return true
		}
	}
	for id, button := range a.toolButtons {
		if handle == button && id != idFileTab {
			return true
		}
	}
	for _, button := range a.inlineViewButtons {
		if handle == button {
			return true
		}
	}
	for _, control := range a.panelItems[idTextTab] {
		if control.handle == handle {
			return true
		}
	}
	return false
}

func (a *app) commitInlineOnBlur(serial uintptr) {
	e := &a.textTool.inline
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if e.serial == uint64(serial) && a.mode == idTextTab && !a.busy && !a.textSettingsFocus(focus) &&
		!a.focusedDocumentView().selection.active() {
		if a.inlineDirty() {
			a.startTextEdit()
		} else if frame := a.inlineCurrent(); frame != nil && frame.newBounds != nil {
			a.clearTextSelection()
		}
	}
}
