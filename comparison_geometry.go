package main

// Comparison columns are local to the document viewport; none of these
// coordinates belong to the outer Tools/Properties docks.
type comparisonColumn struct {
	left, right, documentLeft int
}

func comparisonColumns(left, right, minThumb, maxThumb int, hidden [2]bool) [2]comparisonColumn {
	right = max(left, right)
	mid := left + (right-left)/2
	// Preserve the two-pixel separator whenever both readers can fit.
	halfGap := 0
	if right-left >= 4 {
		halfGap = 1
	}
	columns := [2]comparisonColumn{
		{left: left, right: mid-halfGap},
		{left: mid+halfGap, right: right},
	}
	for i := range columns {
		c := &columns[i]
		c.documentLeft = c.left
		if !hidden[i] {
			width := c.right-c.left
			thumb := max(minThumb,min(maxThumb,width/4))
			// A thumbnail strip must not consume the entire reader.
			c.documentLeft += min(max(0,thumb),max(0,width-1))
		}
	}
	return columns
}
