package main

// WM_CHAR carries UTF-16 code units. Leave shortcuts, paragraph breaks and
// incomplete surrogate pairs to native RichEdit input handling.
func inlineTypedReplacement(ch uintptr, start, end int) bool {
	return start >= 0 && end > start && inlinePrintableUnit(ch)
}

func inlinePrintableUnit(ch uintptr) bool {
	return ch >= 32 && ch != 127 && ch <= 0xffff &&
		(ch < 0xd800 || ch > 0xdfff)
}
