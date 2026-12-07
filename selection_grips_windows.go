package main

import (
	"bytes"
	"unsafe"
)

func selectionHandleAt(pos point, locations [len(cropHandles)]point, core, corner, outer int, allowSkew bool) (cropHandle, bool) {
	var hit cropHandle
	best := outer + 1
	for index, handle := range cropHandles {
		location := locations[index]
		dx, dy := int(absTextDrag(pos.x-location.x)), int(absTextDrag(pos.y-location.y))
		distance := max(dx, dy)
		limit := core
		if handle[0] != 0 && handle[1] != 0 {
			limit = corner
		}
		if distance <= limit && distance < best {
			hit, best = handle, distance
		}
	}
	if hit != (cropHandle{}) || !allowSkew {
		return hit, false
	}
	for index, handle := range cropHandles {
		if handle[0] != 0 && handle[1] != 0 {
			continue
		}
		location := locations[index]
		dx, dy := int(absTextDrag(pos.x-location.x)), int(absTextDrag(pos.y-location.y))
		across, along := dx, dy
		if handle[0] == 0 {
			across, along = dy, dx
		}
		if across <= corner && along <= outer && max(across, along) < best {
			hit, best = handle, max(across, along)
		}
	}
	return hit, hit != (cropHandle{})
}

var rotateGripCursor uintptr

func (a *app) rotationGripCursor() uintptr {
	if rotateGripCursor != 0 {
		return rotateGripCursor
	}
	metrics := user32.NewProc("GetSystemMetrics")
	width, _, _ := metrics.Call(13)  // SM_CXCURSOR
	height, _, _ := metrics.Call(14) // SM_CYCURSOR
	if width >= 24 && height >= 24 && width%16 == 0 {
		size := min(a.scale(22), int(min(width, height))-4)
		mask := uiIcons.mask("i-rotate_right", size)
		if len(mask) == size*size {
			stride := int(width) / 8
			andMask := bytes.Repeat([]byte{0xff}, stride*int(height))
			xorMask := make([]byte, len(andMask))
			offsetX, offsetY := (int(width)-size)/2, (int(height)-size)/2
			ink := func(x, y int) bool { return 0 <= x && x < size && 0 <= y && y < size && mask[y*size+x] >= 100 }
			for y := -1; y <= size; y++ {
				for x := -1; x <= size; x++ {
					solid := ink(x, y)
					if !solid && !ink(x+1, y) && !ink(x-1, y) && !ink(x, y+1) && !ink(x, y-1) {
						continue
					}
					bit := byte(0x80 >> ((offsetX + x) % 8))
					index := (offsetY+y)*stride + (offsetX+x)/8
					andMask[index] &^= bit
					if solid {
						xorMask[index] |= bit
					}
				}
			}
			rotateGripCursor, _, _ = user32.NewProc("CreateCursor").Call(a.instance, width/2, height/2, width, height,
				uintptr(unsafe.Pointer(&andMask[0])), uintptr(unsafe.Pointer(&xorMask[0])))
		}
	}
	if rotateGripCursor == 0 {
		rotateGripCursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32646) // IDC_SIZEALL
	}
	return rotateGripCursor
}
