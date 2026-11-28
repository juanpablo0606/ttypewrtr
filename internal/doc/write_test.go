package doc

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// describe shows spans together with the text they cover, so a failure
// reads like  [Plain "hola "] [Bold "mundo"]  instead of numbers.
func describe(text string, spans []Span) string {
	if len(spans) == 0 {
		return "(none)"
	}
	var parts []string
	for _, s := range spans {
		piece := "?"
		if s.Start >= 0 && s.End <= len(text) && s.Start <= s.End {
			piece = text[s.Start:s.End]
		}
		parts = append(parts, fmt.Sprintf("[%s %q %d..%d]", s.Style, piece, s.Start, s.End))
	}
	return strings.Join(parts, " ")
}

// report builds a small table for a failed case: one row per item.
func report(rows ...[2]string) string {
	var b strings.Builder
	width := 0
	for _, r := range rows {
		width = max(width, len(r[0]))
	}
	b.WriteString("\n")
	for _, r := range rows {
		// a value with several lines keeps them aligned under the first one
		for i, line := range strings.Split(r[1], "\n") {
			key := r[0]
			if i > 0 {
				key = ""
			}
			fmt.Fprintf(&b, "    %-*s │ %s\n", width, key, line)
		}
	}
	return b.String()
}

func TestSegments(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		spans []Span
		want  []Span
	}{
		{"empty text", "", nil, nil},
		{"no styles: one plain segment", "hola", nil, []Span{{0, 4, Plain}}},
		{"style in the middle", "hola mundo ya", []Span{{5, 10, Bold}}, []Span{
			{0, 5, Plain}, {5, 10, Bold}, {10, 13, Plain},
		}},
		{"style at the start", "hola mundo", []Span{{0, 4, Bold}}, []Span{
			{0, 4, Bold}, {4, 10, Plain},
		}},
		{"style at the end", "hola mundo", []Span{{5, 10, Italic}}, []Span{
			{0, 5, Plain}, {5, 10, Italic},
		}},
		{"whole text styled", "hola", []Span{{0, 4, Bold}}, []Span{{0, 4, Bold}}},
		{"two styles touching", "ab", []Span{{0, 1, Bold}, {1, 2, Italic}}, []Span{
			{0, 1, Bold}, {1, 2, Italic},
		}},
		{"plain between two styles", "a b", []Span{{0, 1, Bold}, {2, 3, Italic}}, []Span{
			{0, 1, Bold}, {1, 2, Plain}, {2, 3, Italic},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := segments(tt.text, tt.spans)
			// nil and an empty list mean the same here
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !slices.Equal(got, tt.want) {
				t.Error(report(
					[2]string{"text", fmt.Sprintf("%q", tt.text)},
					[2]string{"spans", describe(tt.text, tt.spans)},
					[2]string{"got", describe(tt.text, got)},
					[2]string{"want", describe(tt.text, tt.want)},
				))
			}
		})
	}
}

func TestWriteInline(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		spans []Span
		want  string
	}{
		{"plain", "hola", nil, "hola"},
		{"plain is escaped", "a*b", nil, `a\*b`},

		{"bold", "hola mundo", []Span{{5, 10, Bold}}, "hola **mundo**"},
		{"italic", "hola mundo", []Span{{0, 4, Italic}}, "*hola* mundo"},
		{"code is not escaped", "ver a*b ya", []Span{{4, 7, Code}}, "ver `a*b` ya"},
		{"bold and italic", "la noche larga", []Span{{3, 8, Bold | Italic}}, "la ***noche*** larga"},
		{"part of a word", "palabra", []Span{{4, 7, Bold}}, "pala**bra**"},
		{"styled text is escaped too", "a*b", []Span{{0, 3, Bold}}, `**a\*b**`},

		// the style that lasts longer goes outside
		{"italic inside bold", "abcdefghij", []Span{{0, 4, Bold}, {4, 8, Bold | Italic}, {8, 10, Bold}},
			"**abcd*efgh*ij**"},
		{"bold inside italic", "abcd efgh ij", []Span{{0, 5, Italic}, {5, 9, Bold | Italic}, {9, 12, Italic}},
			"*abcd **efgh** ij*"},

		// one style closes and another one opens
		{"bold then italic", "a b", []Span{{0, 1, Bold}, {2, 3, Italic}}, "**a** *b*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := writeInline(tt.text, tt.spans)
			if got != tt.want {
				t.Error(report(
					[2]string{"text", fmt.Sprintf("%q", tt.text)},
					[2]string{"segments", describe(tt.text, segments(tt.text, tt.spans))},
					[2]string{"got", got},
					[2]string{"want", tt.want},
				))
			}
		})
	}
}

// What writeInline writes must load back as exactly the same text and spans.
//
// Known limitation, not tested: two styles that overlap without one being
// inside the other (bold on "abcdef" and italic on "defghi") cannot always
// be written in markdown.
func TestWriteInlineRoundTrip(t *testing.T) {
	tests := []struct {
		text  string
		spans []Span
	}{
		{"hola", nil},
		{"hola mundo", []Span{{5, 10, Bold}}},
		{"abcdefghij", []Span{{0, 4, Bold}, {4, 8, Bold | Italic}, {8, 10, Bold}}},
		{"abcd efgh ij", []Span{{0, 5, Italic}, {5, 9, Bold | Italic}, {9, 12, Italic}}},
		{"abcdefghij", []Span{{0, 4, Italic}, {4, 8, Bold | Italic}, {8, 10, Italic}}},
		{"x", []Span{{0, 1, Bold | Italic}}},
		{"ab", []Span{{0, 1, Bold}, {1, 2, Italic}}},
		{"a b", []Span{{0, 1, Bold}, {2, 3, Italic}}},
		{"palabra", []Span{{4, 7, Bold}}},
		{"palabra", []Span{{4, 7, Italic}}},
		{"uno dos", []Span{{0, 7, Bold}}},
		{"a x b", []Span{{2, 3, Code}}},
		{"a x b", []Span{{2, 3, Code | Bold}}},
		{"¡hola!", []Span{{0, 7, Bold}}},
		{"dijo ¡hola! ya", []Span{{5, 12, Italic}}},
		{"uno, dos", []Span{{0, 3, Bold}}},
		{"5*3 es *quince*", []Span{{7, 15, Italic}}},
		{"canción **ñandú**", []Span{{0, 8, Bold}}},
	}

	for _, tt := range tests {
		md := writeInline(tt.text, tt.spans)
		got := Load([]byte(md)).Paras
		want := []Para{{Text: tt.text, Spans: tt.spans}}
		if reflect.DeepEqual(got, want) {
			continue
		}

		loadedText, loadedSpans := "(no paragraph)", "(none)"
		if len(got) == 1 {
			loadedText = fmt.Sprintf("%q", got[0].Text)
			loadedSpans = describe(got[0].Text, got[0].Spans)
		} else if len(got) > 1 {
			loadedText = fmt.Sprintf("%d paragraphs, want 1", len(got))
		}
		t.Error(report(
			[2]string{"1. text", fmt.Sprintf("%q", tt.text)},
			[2]string{"   spans", describe(tt.text, tt.spans)},
			[2]string{"2. written as", md},
			[2]string{"3. loads as text", loadedText},
			[2]string{"   spans", loadedSpans},
		))
	}
}
