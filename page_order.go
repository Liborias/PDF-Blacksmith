package main

import "slices"

// placePages inserts the selected positions as a block at its final index.
// A nil result means the requested order was invalid or unchanged.
func placePages(order, selected []int, first int) []int {
	if len(selected) == 0 || !validPagePositions(len(order), selected) || first < 0 || first > len(order)-len(selected) {
		return nil
	}
	result := make([]int, len(order))
	next, picked := 0, 0
	for index, page := range order {
		if picked < len(selected) && index == selected[picked] {
			result[first+picked] = page
			picked++
			continue
		}
		if next == first {
			next += len(selected)
		}
		if next >= len(result) {
			return nil
		}
		result[next] = page
		next++
	}
	if picked != len(selected) || slices.Equal(order, result) {
		return nil
	}
	return result
}

// dropPosition converts an insertion boundary in the old list into the final index.
func dropPosition(selected []int, boundary int) int {
	before, _ := slices.BinarySearch(selected, boundary)
	return boundary - before
}

// A one-position move swaps each selected run with its adjacent unselected
// page. Both relative orders are preserved, including disjoint selections.
// A selection touching the corresponding boundary cannot move as a whole.
func canStepPages(count int, selected []int, step int) bool {
	if count <= 0 || len(selected) == 0 || (step != -1 && step != 1) {
		return false
	}
	if !validPagePositions(count,selected) { return false }
	return (step < 0 && selected[0] > 0) || (step > 0 && selected[len(selected)-1] < count-1)
}

func stepPages(order, selected []int, step int) (next, selection []int) {
	if !canStepPages(len(order), selected, step) {
		return nil, nil
	}
	next = slices.Clone(order)
	selection = make([]int, len(selected))
	for i, index := range selected {
		selection[i] = index + step
	}
	if step < 0 {
		for _, index := range selected {
			next[index-1], next[index] = next[index], next[index-1]
		}
	} else {
		for i := len(selected)-1; i >= 0; i-- {
			index := selected[i]
			next[index+1], next[index] = next[index], next[index+1]
		}
	}
	return next, selection
}

// All explicit positions must be valid, unique and in document order.
// Reject the entire selection instead of editing a valid-looking subset.
func validPagePositions(count int, selected []int) bool {
	if count<0 || len(selected)>count { return false }
	previous:=-1
	for _, index:=range selected {
		if index<=previous || index>=count { return false }
		previous=index
	}
	return true
}
