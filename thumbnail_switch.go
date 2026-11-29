package main

// LBS_NODATA stores indices rather than document data. Identical counts
// need no native reset: selection and owner-drawn images are refreshed.
func thumbnailCountNeedsUpdate(current,target int) bool {
	return current!=target
}

func thumbnailRestoredTop(saved,count,visible int) int {
	return max(0,min(saved,max(0,count-max(1,visible))))
}
