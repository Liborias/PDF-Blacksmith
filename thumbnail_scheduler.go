package main

import (
	"math"
	"slices"
)

// Match proof.py screen_target(thumbnail=True). Requests below 128 are
// rejected by both PDFium and the Ghostscript fallback.
const (
	thumbnailMinPixels = 128
	thumbnailMaxPixels = 640
	thumbnailCacheSize = 8 << 20
	thumbnailCacheCeiling = 32 << 20
)

type thumbnailCacheEntry struct {
	pixels int
	bytes int64
}

type thumbnailJobPlan struct {
	page, pixels int
	evict []int
}

func thumbnailFrameEstimate(pixels int) int64 {
	p := int64(pixels)+2 // allow raster rounding on each dimension
	return p*p*4
}

// Maintain the existing 1/16 reader-cache share. Only grow the normal
// 8 MiB cap when the number of visible pages needs minimum-size previews.
func thumbnailBudgetFor(cacheLimit int64, count int) int64 {
	demand := thumbnailFrameEstimate(thumbnailMinPixels)*int64(max(0,count))
	return max(0,min(cacheLimit/16, min(int64(thumbnailCacheCeiling), max(int64(thumbnailCacheSize),demand))))
}

func thumbnailTargetPixels(budget int64, count, desired int) int {
	if count <= 0 || budget < thumbnailFrameEstimate(thumbnailMinPixels) { return 0 }
	fair := int(math.Sqrt(float64(budget)/4/float64(count)))-2
	return max(thumbnailMinPixels,min(thumbnailMaxPixels,min(desired,fair)))
}

// Deterministic offscreen-first eviction order; the visible order itself
// is the caller's priority (active drag, overview, then sidebar).
func thumbnailEvictionOrder(visible []int, frames map[int]thumbnailCacheEntry) []int {
	seen := make(map[int]bool,len(visible))
	for _, n := range visible { seen[n]=true }
	var order []int
	for n := range frames {
		if !seen[n] { order=append(order,n) }
	}
	slices.Sort(order)
	for i:=len(visible)-1;i>=0;i-- {
		if _,ok:=frames[visible[i]];ok { order=append(order,visible[i]) }
	}
	return order
}

func thumbnailTrimPlan(visible []int, frames map[int]thumbnailCacheEntry, used,budget int64) []int {
	if used <= budget { return nil }
	var evict []int
	for _,n:=range thumbnailEvictionOrder(visible,frames) {
		evict=append(evict,n)
		used-=frames[n].bytes
		if used<=budget { break }
	}
	return evict
}

// Fill missing previews before sharpening existing ones. Reclaim offscreen
// frames, then only visible frames consuming more than the fair target.
// Never evict an adequate visible frame merely to cycle through pages
// when even the minimum resolution cannot fit. A blocked candidate does
// not end the scan; a later replacement can have a lower incremental cost.
func planThumbnailJob(visible []int, frames map[int]thumbnailCacheEntry, failed map[int]bool, used,budget int64, desired int) thumbnailJobPlan {
	pixels:=thumbnailTargetPixels(budget,len(visible),desired)
	if pixels==0 { return thumbnailJobPlan{} }
	estimate:=thumbnailFrameEstimate(pixels)
	visibleSet:=make(map[int]bool,len(visible))
	for _,n:=range visible { visibleSet[n]=true }
	order:=thumbnailEvictionOrder(visible,frames)
	for _,missing:=range []bool{true,false} {
		for _,n:=range visible {
			frame:=frames[n]
			if failed[n] || (frame.bytes==0)!=missing || frame.pixels>=pixels { continue }
			need:=used+estimate-frame.bytes-budget
			var evict []int
			for _,other:=range order {
				if need<=0 { break }
				if other==n || (visibleSet[other] && frames[other].bytes<=estimate) { continue }
				evict=append(evict,other)
				need-=frames[other].bytes
			}
			if need<=0 { return thumbnailJobPlan{n,pixels,evict} }
		}
	}
	return thumbnailJobPlan{}
}

// Both raw PDFium and decoded PNG previews use tightly packed 32-bit pixels.
// Validate the full raster shape before giving it to Win32 drawing routines.
func validThumbnailRaster(target, width, height, size int) bool {
	return target >= thumbnailMinPixels && target <= thumbnailMaxPixels &&
		width > 0 && height > 0 && width <= target+2 && height <= target+2 &&
		int64(size) == int64(width)*int64(height)*4
}
