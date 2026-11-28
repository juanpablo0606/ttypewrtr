package doc

import (
	"strings"
	"unicode/utf8"
)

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

// flatten returns the whole text of d, one paragraph per line, and the
// spans of all its paragraphs with positions in that whole text.
func (d Doc) flatten() (string, []Span) {

	out := []Span{}
	last := 0
	for _, p := range d.Paras {
		for _, s := range p.Spans {
			s.Start += last
			s.End += last
			out = appendSpan(out, s)
		}
		//+1 for the \n
		last += len(p.Text) + 1
	}
	return d.Text(), out
}

// splitLines splits text into lines and gives each line its own spans,
// with positions relative to the start of the line. A span that crosses a
// line break is cut into one piece per line, and line breaks themselves are
// never part of a span.
func splitLines(text string, spans []Span) ([]string, [][]Span) {

	splits := strings.Split(text, "\n")
	outSpans := make([][]Span, len(splits))

	lineStart := 0
	for i, l := range splits {
		lineEnd := lineStart + len(l)
		for _, s := range spans {
			cut := Span{
				Start: max(s.Start, lineStart) - lineStart,
				End:   min(s.End, lineEnd) - lineStart,
				Style: s.Style,
			}

			outSpans[i] = appendSpan(outSpans[i], cut)
		}
		lineStart += len(l) + 1
	}
	return splits, outSpans

}

// Apply returns d updated after its text changed from d.Text() to after.
// Styles follow the text. Paragraphs keep their kind, level and alignment;
// the paragraphs the edit creates or joins (for example with Enter or
// Backspace) take those of the paragraph where the edit starts.
func (d Doc) Apply(after string) Doc {
	before, spans := d.flatten()

	e := diff(before, after)

	if e.Removed == 0 && e.Added == "" {
		return d
	}

	spans = shiftSpans(spans, e)

	lines, lineSpans := splitLines(after, spans)

	first := strings.Count(before[:e.Pos], "\n")
	removed := strings.Count(before[e.Pos:e.Pos+e.Removed], "\n")
	added := strings.Count(e.Added, "\n")

	get := func(i int) Para {
		if i < len(d.Paras) {
			return d.Paras[i]
		}
		return Para{}
	}

	var out Doc
	for j, line := range lines {
		var src int
		if j < first {
			src = j // before the edit: the same paragraph
		} else if j <= first+added {
			src = first // made or touched by the edit: the one where it started
		} else {
			src = j - added + removed // after the edit: moved by the line breaks
		}

		old := get(src)
		out.Paras = append(out.Paras, Para{
			Kind:  old.Kind,
			Level: old.Level,
			Align: old.Align,
			Text:  line,
			Spans: lineSpans[j],
		})
	}
	return out
}
