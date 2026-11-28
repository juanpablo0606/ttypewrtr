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
