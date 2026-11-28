package doc

import (
	"slices"
	"strings"
)

// escapeText writes text so that, in a markdown file, it is read back as
// exactly the same text and never as markdown symbols.
func escapeText(text string) string {
	r := []rune(text)
	var b strings.Builder

	digits := 0
	for digits < len(r) && r[digits] >= '0' && r[digits] <= '9' {
		digits++
	}
	numbered := digits > 0 &&
		digits < len(r) && (r[digits] == '.' || r[digits] == ')') &&
		(digits+1 == len(r) || r[digits+1] == ' ')

	for i, c := range r {
		if c == '&' {
			b.WriteString("&amp;")
			continue
		}
		if strings.ContainsRune("\\*_`[]<", c) ||
			(i == 0 && strings.ContainsRune("#>-+:", c)) ||
			(numbered && i == digits) {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func segments(text string, spans []Span) []Span {
	segment := []Span{}

	if text == "" {
		return segment
	}

	if spans == nil {
		return []Span{Span{
			Start: 0,
			End:   len(text),
			Style: Plain,
		},
		}
	}

	textIndex := 0

	for i, s := range spans {

		if s.Start > textIndex {
			segment = appendSpan(segment, Span{
				Start: textIndex,
				End:   s.Start,
				Style: Plain,
			})
		}
		segment = appendSpan(segment, s)
		if i == len(spans)-1 && s.End < len(text) {
			segment = appendSpan(segment, Span{
				Start: s.End,
				End:   len(text),
				Style: Plain,
			})
		}
		textIndex = s.End
	}

	return segment
}

func writeInline(text string, spans []Span) string {
	seg := segments(text, spans)
	order := []Style{Bold, Italic, Code}
	var b strings.Builder
	open := []Style{}

	for _, s := range seg {
		k := -1
		for i, o := range open {
			if !s.Style.Has(o) {
				k = i
				break
			}
		}

		if k != -1 {
			for len(open) > k {
				last := open[len(open)-1]
				b.WriteString(marker(last))
				open = open[:len(open)-1]
			}
		}

		for _, styl := range order {
			if s.Style.Has(styl) && !slices.Contains(open, styl) {
				b.WriteString(marker(styl))
				open = append(open, styl)
			}
		}
		piece := text[s.Start:s.End]
		if !s.Style.Has(Code) {
			piece = escapeText(piece)
		}
		b.WriteString(piece)

	}

	for _, o := range slices.Backward(open) {
		b.WriteString(marker(o))
	}

	return b.String()
}

func marker(s Style) string {
	switch s {
	case Bold:
		return "**"
	case Italic:
		return "*"
	case Code:
		return "`"
	}
	return ""
}
