package doc

import "unicode/utf8"

// Edit describes one change in a text: at byte Pos, Removed bytes were
// deleted and Added was inserted in their place.
type Edit struct {
	Pos     int
	Removed int
	Added   string
}

// diff finds the edit that turns before into after. The edit is as small
// as possible, and Pos and Removed never cut a letter in half.
func diff(before, after string) Edit {

	minLen := min(len(before), len(after))
	fromStart := 0
	for fromStart < minLen && before[fromStart] == after[fromStart] {
		fromStart++
	}
	fromEnd := 0
	for fromEnd < minLen-fromStart && before[len(before)-1-fromEnd] == after[len(after)-1-fromEnd] {
		fromEnd++
	}

	for fromStart > 0 && fromStart < len(before) && !utf8.RuneStart(before[fromStart]) {
		fromStart--
	}

	for fromEnd > 0 && !utf8.RuneStart(before[len(before)-fromEnd]) {
		fromEnd--
	}

	return Edit{
		Pos:     fromStart,
		Removed: len(before) - fromStart - fromEnd,
		Added:   after[fromStart : len(after)-fromEnd],
	}

}

// shiftSpans moves the spans of a text so they follow an edit of that
// text. Spans after the edit move by the change in size, spans inside the
// removed part shrink or disappear, and text added strictly inside a span
// becomes part of it. Text added right at the start or end of a span does
// not.
func shiftSpans(spans []Span, e Edit) []Span {
	sizeOfChange := len(e.Added) - e.Removed
	newSpans := []Span{}

	for _, s := range spans {
		start := s.Start
		end := s.End
		if s.Start < e.Pos {
		} else if s.Start >= e.Pos+e.Removed {
			start += sizeOfChange
		} else {
			start = e.Pos + len(e.Added)
		}

		if s.End <= e.Pos {
		} else if s.End >= e.Pos+e.Removed {
			end += sizeOfChange
		} else {
			end = e.Pos
		}

		newSpans = appendSpan(newSpans, Span{start, end, s.Style})
	}

	return newSpans
}
