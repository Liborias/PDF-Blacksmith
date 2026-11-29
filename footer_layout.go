package main

// Width allocation starts to the right of the existing reader controls.
// Preserve both legacy message fields before adding supplementary metadata.
type footerSlotWidths struct {
	mode, dirty, tool, help, status int
}

func fitFooterSlots(available, gap, mode, dirty, tool, helpMin, statusMin, statusPreferred int) footerSlotWidths {
	var p footerSlotWidths
	remaining := max(0, available)
	allocate := func(w int) int {
		if w <= 0 || remaining < w+gap {
			return 0
		}
		remaining -= w+gap
		return w
	}
	// The message field is mandatory whenever there is any room.
	p.status = min(statusMin, remaining)
	remaining -= p.status
	p.help = allocate(helpMin)
	// Dirty status is more important than decorative tool and view labels.
	p.dirty = allocate(dirty)
	p.mode = allocate(mode)
	p.tool = allocate(tool)
	extra := min(max(0, statusPreferred-p.status), remaining)
	p.status += extra
	remaining -= extra
	if p.help > 0 {
		p.help += remaining
	} else {
		p.status += remaining
	}
	return p
}

// A compact document strip lives before the status/help slots. Reserve the
// minimum status space first and the existing help slot when there is room.
// Closing and selecting documents remain available through keyboard shortcuts
// even when the window is too narrow to show the corresponding controls.
type footerDocumentStrip struct {
	name,close,list,location,used int
}

func fitFooterDocumentStrip(available,gap,button,namePreferred,nameMin,locationPreferred,statusMin,helpMin int,hasDocument,multiple,comparison bool) footerDocumentStrip {
	var p footerDocumentStrip
	if !hasDocument { return p }
	room:=max(0,available-statusMin)
	take:=func(w int) int {
		if w<=0 || room<w+gap { return 0 }
		room-=w+gap
		p.used+=w+gap
		return w
	}
	p.close=take(button)
	if multiple { p.list=take(button) }
	if comparison { return p }
	// Preserve the help band when it can coexist with a minimum filename.
	if room>=helpMin+gap+nameMin+gap { room-=helpMin+gap }
	if locationPreferred>0 && room>=nameMin+gap+locationPreferred+gap {
		p.location=take(locationPreferred)
	}
	if room>=nameMin+gap {
		p.name=take(min(namePreferred,room-gap))
	}
	return p
}
