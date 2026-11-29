package main

import (
	"os"
	"slices"
)

type parkedThumbnailCache struct {
	cache pageCache
	path string
	info os.FileInfo
	order,rotations []int
	touched uint64
}

// Only the UI thread transfers completed frames. No worker owns this
// map; render jobs still carry the existing reader generation and cannot
// populate a different document after resetRendering increments it.
func (v *documentView) parkThumbnails(tab *documentTab) {
	tab.parkedThumbnails=parkedThumbnailCache{}
	if !v.ready() || v.thumbnails.bytes<=0 || !v.sourceUnchanged() { return }
	path,info:=v.readSource()
	v.app.parkedThumbnailClock++
	tab.parkedThumbnails=parkedThumbnailCache{
		cache:v.thumbnails,path:path,info:info,
		order:slices.Clone(v.order),rotations:slices.Clone(v.rotations),
		touched:v.app.parkedThumbnailClock,
	}
	// Transfer ownership, not a shallow shared reference. resetRendering
	// can clear the live reader without affecting the parked bitmaps.
	v.thumbnails=pageCache{}
}

func (v *documentView) restoreParkedThumbnails(tab *documentTab) {
	saved:=tab.parkedThumbnails
	tab.parkedThumbnails=parkedThumbnailCache{}
	if !v.ready() || saved.cache.bytes<=0 { return }
	path,info:=v.readSource()
	same:=saved.info!=nil && info!=nil && os.SameFile(saved.info,info) &&
		saved.info.Size()==info.Size() && saved.info.ModTime().Equal(info.ModTime()) &&
		v.sourceUnchanged()
	if !thumbnailSnapshotMatches(saved.path,path,same,saved.order,v.order,saved.rotations,v.rotations) { return }
	v.thumbnails=saved.cache
	// Retry transient failures only for pages without a valid cached frame.
	v.thumbnails.failed=make(map[int]bool)
}

func (a *app) parkedThumbnailBytes() (total int64) {
	for _,tab:=range a.tabs { total+=tab.parkedThumbnails.cache.bytes }
	return total
}

func (a *app) trimParkedThumbnails(budget int64) int64 {
	total:=a.parkedThumbnailBytes()
	if total<=budget { return total }
	entries:=make([]parkedThumbnailEntry,len(a.tabs))
	for i,tab:=range a.tabs {
		saved:=tab.parkedThumbnails
		entries[i]=parkedThumbnailEntry{saved.cache.bytes,saved.touched}
	}
	for _,i:=range parkedThumbnailEvictions(entries,budget) {
		tab:=a.tabs[i]
		total-=tab.parkedThumbnails.cache.bytes
		tab.parkedThumbnails=parkedThumbnailCache{}
	}
	return total
}


// Retain completed, undamaged normal-reading frames and detail tiles.
// Proof frames have separate rendering identity and are not moved here.
type parkedReadingCache struct {
	cache pageCache
	details map[screenTile]detailFrame
	detailBytes int64
	detailClock uint64
	path,box string
	info os.FileInfo
	order,rotations []int
	touched uint64
}

func (v *documentView) parkReading(tab *documentTab) {
	tab.parkedReading=parkedReadingCache{}
	if !v.ready() || (v.reading.bytes<=0 && v.detailBytes<=0) || !v.sourceUnchanged() {return}
	// The reading cache is keyed by the normal screen box, even in proof mode.
	boxes:=[...]string{"crop","media","trim","bleed"}
	index:=v.secondaryBox
	if !v.secondary {index=max(0,comboIndex(v.screenBox))}
	if index<0 || index>=len(boxes) {return}
	for tile:=range v.rasterDamage {
		if tile.Zoom==0 {v.reading.remove(tile.page)} else {delete(v.detailFrames,tile)}
	}
	// Recount retained bytes rather than trusting historical counters.
	var detailBytes int64
	for tile,frame:=range v.detailFrames {
		if frame.image==nil || tile.Zoom<=0 || tile.page<1 || tile.page>len(v.rotations) {delete(v.detailFrames,tile);continue}
		detailBytes+=int64(len(frame.image.pixels))
	}
	if v.reading.bytes<=0 && detailBytes<=0 {return}
	path,info:=v.readSource()
	v.app.parkedThumbnailClock++
	tab.parkedReading=parkedReadingCache{cache:v.reading,details:v.detailFrames,detailBytes:detailBytes,detailClock:v.detailClock,path:path,box:boxes[index],info:info,order:slices.Clone(v.order),rotations:slices.Clone(v.rotations),touched:v.app.parkedThumbnailClock}
	v.reading=pageCache{}
	// clearDetails may remove damaged frames during reset; keep its map writable.
	v.reading.clear()
	v.detailFrames=make(map[screenTile]detailFrame)
	v.detailBytes=0
	v.detailClock=0
}

func (v *documentView) restoreParkedReading(tab *documentTab) {
	saved:=tab.parkedReading
	tab.parkedReading=parkedReadingCache{}
	if !v.ready() || saved.bytes()<=0 {return}
	boxes:=[...]string{"crop","media","trim","bleed"}
	index:=v.secondaryBox
	if !v.secondary {index=max(0,comboIndex(v.screenBox))}
	if index<0 || index>=len(boxes) || saved.box!=boxes[index] {return}
	path,info:=v.readSource()
	same:=saved.info!=nil && info!=nil && os.SameFile(saved.info,info) && saved.info.Size()==info.Size() && saved.info.ModTime().Equal(info.ModTime()) && v.sourceUnchanged()
	if !thumbnailSnapshotMatches(saved.path,path,same,saved.order,v.order,saved.rotations,v.rotations) {return}
	v.reading=saved.cache
	v.reading.failed=make(map[int]bool)
	v.detailFrames=saved.details
	if v.detailFrames==nil {v.detailFrames=make(map[screenTile]detailFrame)}
	v.detailBytes=saved.detailBytes
	v.detailClock=saved.detailClock
	v.visibleDetails=nil
	v.failedDetails=make(map[screenTile]bool)
}

func (p parkedReadingCache) bytes() int64 {return p.cache.bytes+p.detailBytes}

func (a *app) parkedReadingBytes() (total int64) {
	for _,tab:=range a.tabs {total+=tab.parkedReading.bytes()}
	return
}

func (a *app) trimParkedReading(budget int64) int64 {
	total:=a.parkedReadingBytes()
	if total<=budget {return total}
	entries:=make([]parkedThumbnailEntry,len(a.tabs))
	for i,tab:=range a.tabs {saved:=tab.parkedReading;entries[i]=parkedThumbnailEntry{saved.bytes(),saved.touched}}
	for _,i:=range parkedThumbnailEvictions(entries,budget) {
		tab:=a.tabs[i]
		total-=tab.parkedReading.bytes()
		tab.parkedReading=parkedReadingCache{}
	}
	return total
}
