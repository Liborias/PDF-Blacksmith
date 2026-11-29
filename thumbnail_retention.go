package main

import "slices"

// Parked thumbnails share the existing reader budget. Keep at most an
// eighth of that budget (and never more than 64 MiB) across all inactive tabs.
const parkedThumbnailCeiling = 64 << 20

func parkedThumbnailBudget(readerLimit int64) int64 {
	return max(0,min(int64(parkedThumbnailCeiling),readerLimit/8))
}

type parkedThumbnailEntry struct {
	bytes int64
	touched uint64
}

// Evict entire inactive caches oldest first; the newest visible reader
// retains its own independent thumbnail budget.
func parkedThumbnailEvictions(entries []parkedThumbnailEntry,budget int64) []int {
	var total int64
	var order []int
	for i,entry:=range entries {
		if entry.bytes<=0 { continue }
		total+=entry.bytes
		order=append(order,i)
	}
	slices.SortStableFunc(order,func(i,j int)int{
		if entries[i].touched<entries[j].touched { return -1 }
		if entries[i].touched>entries[j].touched { return 1 }
		return 0
	})
	var evict []int
	for _,i:=range order {
		if total<=max(0,budget) { break }
		evict=append(evict,i)
		total-=entries[i].bytes
	}
	return evict
}

// Snapshots are conservative: reuse only for exactly the stored revision
// and page mapping, with identical per-source rotations.
func thumbnailSnapshotMatches(savedPath,path string,sameSource bool,savedOrder,order,savedRotations,rotations []int) bool {
	return savedPath!="" && savedPath==path && sameSource &&
		slices.Equal(savedOrder,order) && slices.Equal(savedRotations,rotations)
}
