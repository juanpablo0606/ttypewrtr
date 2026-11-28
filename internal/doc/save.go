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
		return []Span{{
			Start: 0,
			End:   len(text),
			Style: Plain,
		}}
	}

	textIndex := 0

	for _, s := range spans {

		segment = appendSpan(segment, Span{
			Start: textIndex,
			End:   s.Start,
			Style: Plain,
		})

		segment = appendSpan(segment, s)

		textIndex = s.End
	}
	last := len(spans) - 1
	if spans[last].End < len(text) {
		segment = appendSpan(segment, Span{
			Start: spans[last].End,
			End:   len(text),
			Style: Plain,
		})
	}

	return segment
}

func writeInline(text string, spans []Span) string {
	segs := segments(text, spans)
	order := []Style{Bold, Italic, Code}
	var b strings.Builder
	open := []Style{}

	for _, s := range segs {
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

// writePara writes one paragraph as a markdown block: its prefix for its
// kind, then its text with styles. Alignment is not written here.
func writePara(p Para) string {

	if p.Text == "" {
		return "&nbsp;"
	}
	kindPrefix := prefix(p)
	return kindPrefix + writeInline(p.Text, p.Spans)

}

func prefix(p Para) string {
	switch p.Kind {
	case KindHeading:
		return strings.Repeat("#", p.Level) + " "
	case KindQuote:
		return "> "
	case KindListItem:
		return "- "
	}
	return ""
}

// fenceLine returns the line that opens a block with alignment a, like
// "::: center". For AlignDefault it returns ":::", which closes a block.
func fenceLine(a Align) string {
	for s, fa := range fenceAligns {
		if fa == a {
			return s
		}
	}
	return ""
}

// Save writes d as a markdown document that Load reads back as the same
// Doc. Blocks are separated by a blank line, and the file ends with a
// newline. Neighbor paragraphs with the same alignment share one block.
func Save(d Doc) []byte {

	if len(d.Paras) == 0 {
		return []byte{}
	}

	blocks := []string{}
	curAlign := AlignDefault

	for _, p := range d.Paras {
		if p.Align != curAlign {
			if curAlign != AlignDefault {
				blocks = append(blocks, fenceLine(AlignDefault))
			}
			if p.Align != AlignDefault {
				blocks = append(blocks, fenceLine(p.Align))

			}
			curAlign = p.Align
		}

		blocks = append(blocks, writePara(p))

	}

	if curAlign != AlignDefault {
		blocks = append(blocks, fenceLine(AlignDefault))
	}
	s := strings.Join(blocks, "\n\n") + "\n"
	return []byte(s)

}
