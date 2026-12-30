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
	idPickName = 19578
	idPickFile = 19579
)

var faceScopes = [...]saveEmbedding{usedCharacters, usedFaces, usedFamilies}
var faceLabels = [...]uiMessage{"win32.FontCheck.Subset", "win32.FontCheck.Face", "win32.FontCheck.Family"}

type faceEmbeddingPanel struct {
	list, global, pickName, pickFile uintptr
	candidates                       map[string][]systemFaceFile
	selected                         map[string]string
	ambiguous                        []string
	radios                           [3]uintptr
	key                              saveFontKey
	names                            []string
	modes                            map[string]saveEmbedding
	blocked                          map[string]string
}

func (f *faceEmbeddingPanel) build(a *app, y int) {
	f.list = a.add("LISTBOX", "", idFaceList, 16, y, 298, 124, wsTabstop|0x00800000|0x00200000|0x101, 0, a.normalFont)
	f.pickName = a.combo(idPickName, 16, y+128, 298, []string{""})
	f.pickFile = a.combo(idPickFile, 16, y+162, 298, []string{""})
	for i, label := range faceLabels {
		f.radios[i] = a.uiButton(label, idFaceScope+i, 16, y+196+i*30, 298, bsAutoCheck)
	}
	f.global = a.uiButton("win32.FontCheck.Reset", idFaceReset, 16, y+290, 298, 0)
}
func (f *faceEmbeddingPanel) contains(h uintptr) bool {
	return h == f.list || h == f.global || slices.Contains(f.radios[:], h)
}
func (f *faceEmbeddingPanel) reset() {
	f.names = nil
	f.candidates = nil
	f.selected = nil
	f.ambiguous = nil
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
	old := f.selected
	f.reset()
	f.key = p.fonts.key
	f.candidates = r.Candidates
	f.selected = map[string]string{}
	for name, options := range f.candidates {
		if len(options) == 0 {
			continue
		}
		f.ambiguous = append(f.ambiguous, name)
		for _, opt := range options {
			if opt.Key == old[name] {
				f.selected[name] = opt.Key
			}
		}
	}
	slices.Sort(f.ambiguous)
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
		if e.Status == "blocked" && len(f.candidates[e.Name]) == 0 {
			f.blocked[e.Name] = (saveFontStatus{Status: e.Status, Reasons: e.Reasons}).label(a.uiLocale)
		}
	}
	if len(f.names) == 0 {
		f.reset()
		return
	}
	for name := range f.modes {
		if previous[name] != "" && !f.unavailable(name) {
			f.modes[name] = previous[name]
		}
	}
	slices.Sort(f.names)
	f.fill(a, 0)
	f.selectSource(a, f.current())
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
	setEnabled(f.pickName, ready)
	setEnabled(f.pickFile, ready)
	for i, h := range f.radios {
		hint := a.uiText(faceLabels[i])
		if i != 0 && f.blocked[name] != "" {
			hint = f.blocked[name]
		}
		if i != 0 && len(f.candidates[name]) > 0 && f.selected[name] == "" {
			hint = a.uiText("win32.FilePick.Please")
		}
		if a.tooltipCaptions[h].label != hint {
			a.setTooltip(h, hint)
		}
		setEnabled(h, ready && name != "" && (i == 0 || !f.unavailable(name)))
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
		f.selectSource(a, f.current())
		p.refreshFaces(a)
	case id == idPickName && n == 1:
		i := comboIndex(f.pickName)
		if i < 0 || i >= len(f.ambiguous) {
			return true
		}
		name := f.ambiguous[i]
		if row := slices.Index(f.names, name); row >= 0 {
			sendMessage.Call(f.list, 0x186, uintptr(row), 0)
		}
		f.selectSource(a, name)
		p.refreshFaces(a)
	case id == idPickFile && n == 1:
		i := comboIndex(f.pickName)
		if i < 0 || i >= len(f.ambiguous) {
			return true
		}
		name := f.ambiguous[i]
		index := comboIndex(f.pickFile)
		if index < 0 || index > len(f.candidates[name]) {
			return true
		}
		if index == 0 {
			delete(f.selected, name)
			if f.modes[name] != "" {
				f.modes[name] = usedCharacters
			}
		} else {
			f.selected[name] = f.candidates[name][index-1].Key
		}
		f.selectSource(a, name)
		f.fill(a, slices.Index(f.names, f.current()))
		p.scope = f.scope()
		setText(p.report, "")
		a.layoutPanel()
	case id == idFaceReset && n == 0:
		f.reset()
		p.scope = keepEmbedding
		a.layoutPanel()
		a.revealPropertyControl(p.summary)
	case id >= idFaceScope && id < idFaceScope+len(faceScopes) && n == 0:
		name := f.current()
		if name == "" || (id != idFaceScope && f.unavailable(name)) {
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

func (f *faceEmbeddingPanel) unavailable(name string) bool {
	return f.blocked[name] != "" || len(f.candidates[name]) > 0 && f.selected[name] == ""
}
func (f *faceEmbeddingPanel) picks() map[string]string {
	result := map[string]string{}
	family := f.scope() == usedFamilies
	for k, v := range f.selected {
		if family || f.modes[k] == usedFaces {
			result[k] = v
		}
	}
	return result
}
func (f *faceEmbeddingPanel) selectSource(a *app, name string) {
	if len(f.ambiguous) == 0 {
		return
	}
	index := max(0, slices.Index(f.ambiguous, name))
	name = f.ambiguous[index]
	names := make([]string, len(f.ambiguous))
	for i, n := range f.ambiguous {
		names[i] = a.uiText("win32.FilePick.Name") + " · " + fontLabel(n)
	}
	set := func(h uintptr, labels []string, i int) {
		c := a.choices[h]
		c.names = labels
		c.index = -1
		c.selectIndex(i)
		a.setTooltip(h, labels[i])
	}
	set(f.pickName, names, index)
	labels := []string{a.uiText("win32.FilePick.Please")}
	active := 0
	for i, opt := range f.candidates[name] {
		labels = append(labels, fontLabel(opt.Label))
		if opt.Key == f.selected[name] {
			active = i + 1
		}
	}
	set(f.pickFile, labels, active)
}
