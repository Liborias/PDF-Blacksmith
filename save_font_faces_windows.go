package main

import (
	"maps"
	"slices"
	"unsafe"
)

const (
	idFaceList = 19572 + iota
	idFaceReset
	idFaceScope
)

var faceScopes = [...]saveEmbedding{usedCharacters, usedFaces, usedFamilies}
var faceLabels = [...]uiMessage{"win32.FontCheck.Subset", "win32.FontCheck.Face", "win32.FontCheck.Family"}

type faceEmbeddingPanel struct {
	list, global uintptr
	radios       [3]uintptr
	key          saveFontKey
	names        []string
	modes        map[string]saveEmbedding
	blocked      map[string]string
}

func (f *faceEmbeddingPanel) build(a *app, y int) {
	f.list = a.add("LISTBOX", "", idFaceList, 16, y, 298, 124, wsTabstop|0x00800000|0x00200000|0x101, 0, a.normalFont)
	for i, label := range faceLabels {
		f.radios[i] = a.uiButton(label, idFaceScope+i, 16, y+128+i*30, 298, bsAutoCheck)
	}
	f.global = a.uiButton("win32.FontCheck.Reset", idFaceReset, 16, y+222, 298, 0)
}
func (f *faceEmbeddingPanel) contains(h uintptr) bool {
	return h == f.list || h == f.global || slices.Contains(f.radios[:], h)
}
func (f *faceEmbeddingPanel) reset() {
	f.names = nil
	f.key = saveFontKey{}
	f.modes = nil
	f.blocked = nil
	if f.list != 0 {
		sendMessage.Call(f.list, 0x184, 0, 0)
	}
}
func (f *faceEmbeddingPanel) snapshot() map[string]saveEmbedding { return maps.Clone(f.modes) }
func (f *faceEmbeddingPanel) scope() saveEmbedding {
	result := usedCharacters
	for _, s := range f.modes {
		if s == usedFamilies {
			return s
		}
		if s == usedFaces {
			result = s
		}
	}
	return result
}
func (f *faceEmbeddingPanel) current() string {
	i, _, _ := sendMessage.Call(f.list, 0x188, 0, 0)
	if i >= uintptr(len(f.names)) {
		return ""
	}
	return f.names[i]
}
func (f *faceEmbeddingPanel) fill(a *app, index int) {
	sendMessage.Call(f.list, 0x184, 0, 0)
	for _, name := range f.names {
		label := fontLabel(name) + "  ·  " + a.uiText(faceLabels[slices.Index(faceScopes[:], f.modes[name])])
		sendMessage.Call(f.list, 0x180, 0, uintptr(unsafe.Pointer(wideString(label))))
	}
	sendMessage.Call(f.list, 0x186, uintptr(index), 0)
}
func (p *saveAsPanel) populateFaces(a *app, r *saveFontReport) {
	f := &p.faces
	if p.fonts.key.mode != "" || a.view.password != "" {
		return
	}
	previous := f.modes
	f.reset()
	f.key = p.fonts.key
	f.modes = map[string]saveEmbedding{}
	f.blocked = map[string]string{}
	for _, e := range r.Checks {
		if e.Unused || e.Name == "" {
			continue
		}
		if _, ok := f.modes[e.Name]; !ok {
			f.names = append(f.names, e.Name)
			f.modes[e.Name] = usedCharacters
		}
		if e.Status == "blocked" {
			f.blocked[e.Name] = (saveFontStatus{Status: e.Status, Reasons: e.Reasons}).label(a.uiLocale)
		}
	}
	if len(f.names) == 0 {
		f.reset()
		return
	}
	for name := range f.modes {
		if previous[name] != "" && f.blocked[name] == "" {
			f.modes[name] = previous[name]
		}
	}
	slices.Sort(f.names)
	f.fill(a, 0)
	p.scope = f.scope()
}
func (p *saveAsPanel) refreshFaces(a *app) {
	f := &p.faces
	if len(f.names) == 0 {
		return
	}
	if f.key != a.currentFontKey() {
		f.reset()
		p.scope = keepEmbedding
		return
	}
	name := f.current()
	ready := !a.busy && p.fonts.done == nil
	setEnabled(f.list, ready)
	setEnabled(f.global, ready)
	for i, h := range f.radios {
		hint := a.uiText(faceLabels[i])
		if i != 0 && f.blocked[name] != "" {
			hint = f.blocked[name]
		}
		if a.tooltipCaptions[h].label != hint {
			a.setTooltip(h, hint)
		}
		setEnabled(h, ready && name != "" && (i == 0 || f.blocked[name] == ""))
		if a.checked(h) != (f.modes[name] == faceScopes[i]) {
			a.setChecked(h, f.modes[name] == faceScopes[i])
		}
	}
}
func (p *saveAsPanel) faceCommand(a *app, id, n int) bool {
	if id == idSaveFontCheck && n == 0 {
		a.checkSaveFonts()
		return true
	}
	f := &p.faces
	if len(f.names) == 0 || a.busy || p.fonts.done != nil || f.key != a.currentFontKey() {
		return false
	}
	switch {
	case id == idFaceList && n == 1:
		p.refreshFaces(a)
	case id == idFaceReset && n == 0:
		f.reset()
		p.scope = keepEmbedding
		a.layoutPanel()
		a.revealPropertyControl(p.summary)
	case id >= idFaceScope && id < idFaceScope+len(faceScopes) && n == 0:
		name := f.current()
		if name == "" || (id != idFaceScope && f.blocked[name] != "") {
			return true
		}
		f.modes[name] = faceScopes[id-idFaceScope]
		f.fill(a, slices.Index(f.names, name))
		p.scope = f.scope()
		setText(p.report, "")
		a.layoutPanel()
	default:
		return false
	}
	return true
}
