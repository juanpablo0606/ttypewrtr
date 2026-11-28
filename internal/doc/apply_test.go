package doc

import (
	"fmt"
	"reflect"
	"testing"
)

func TestApply(t *testing.T) {
	tests := []struct {
		name  string
		doc   []Para
		after string
		want  []Para
	}{
		{"no change",
			[]Para{{Text: "hola", Spans: []Span{{0, 4, Bold}}}},
			"hola",
			[]Para{{Text: "hola", Spans: []Span{{0, 4, Bold}}}}},

		// typing inside one paragraph
		{"type in a paragraph: its styles move, its kind stays",
			[]Para{
				{Kind: KindHeading, Level: 1, Text: "Título"},
				{Text: "hola mundo", Spans: []Span{{5, 10, Bold}}},
			},
			"Título\nhola, mundo",
			[]Para{
				{Kind: KindHeading, Level: 1, Text: "Título"},
				{Text: "hola, mundo", Spans: []Span{{6, 11, Bold}}},
			}},
		{"type in the first paragraph: the second one does not change",
			[]Para{
				{Text: "uno"},
				{Text: "dos", Spans: []Span{{0, 3, Italic}}},
			},
			"uno!\ndos",
			[]Para{
				{Text: "uno!"},
				{Text: "dos", Spans: []Span{{0, 3, Italic}}},
			}},
		{"alignment stays",
			[]Para{{Align: AlignCenter, Text: "a"}, {Text: "b"}},
			"a\nbc",
			[]Para{{Align: AlignCenter, Text: "a"}, {Text: "bc"}}},

		// Enter: one paragraph becomes two
		{"Enter in the middle of a paragraph",
			[]Para{{Text: "hola mundo", Spans: []Span{{5, 10, Bold}}}},
			"hola \nmundo",
			[]Para{
				{Text: "hola "},
				{Text: "mundo", Spans: []Span{{0, 5, Bold}}},
			}},
		{"Enter in a heading: both parts are headings",
			[]Para{{Kind: KindHeading, Level: 2, Align: AlignCenter, Text: "La noche"}},
			"La\n noche",
			[]Para{
				{Kind: KindHeading, Level: 2, Align: AlignCenter, Text: "La"},
				{Kind: KindHeading, Level: 2, Align: AlignCenter, Text: " noche"},
			}},
		{"Enter inside bold cuts it in two",
			[]Para{{Text: "abcd", Spans: []Span{{0, 4, Bold}}}},
			"ab\ncd",
			[]Para{
				{Text: "ab", Spans: []Span{{0, 2, Bold}}},
				{Text: "cd", Spans: []Span{{0, 2, Bold}}},
			}},

		// Backspace at the start of a line: two paragraphs become one
		{"join two paragraphs: the first one's kind wins",
			[]Para{
				{Text: "uno"},
				{Kind: KindQuote, Text: "dos", Spans: []Span{{0, 3, Italic}}},
			},
			"unodos",
			[]Para{{Text: "unodos", Spans: []Span{{3, 6, Italic}}}}},

		// edits over several paragraphs
		{"delete from one paragraph to another",
			[]Para{
				{Kind: KindHeading, Level: 1, Text: "uno"},
				{Text: "dos"},
				{Kind: KindQuote, Text: "tres"},
				{Text: "cuatro"},
			},
			"unres\ncuatro",
			[]Para{
				{Kind: KindHeading, Level: 1, Text: "unres"},
				{Text: "cuatro"},
			}},
		{"paste several lines",
			[]Para{{Kind: KindQuote, Text: "ab"}, {Text: "fin"}},
			"a1\n2\n3b\nfin",
			[]Para{
				{Kind: KindQuote, Text: "a1"},
				{Kind: KindQuote, Text: "2"},
				{Kind: KindQuote, Text: "3b"},
				{Text: "fin"},
			}},

		// empty documents
		{"type in an empty document",
			nil,
			"a",
			[]Para{{Text: "a"}}},
		{"delete everything: one empty paragraph remains",
			[]Para{{Text: "hola", Spans: []Span{{0, 4, Bold}}}},
			"",
			[]Para{{}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Doc{Paras: tt.doc}
			got := d.Apply(tt.after)
			if !reflect.DeepEqual(got.Paras, tt.want) {
				t.Error(report(
					[2]string{"before", describeParas(tt.doc)},
					[2]string{"after", fmt.Sprintf("%q", tt.after)},
					[2]string{"got", describeParas(got.Paras)},
					[2]string{"want", describeParas(tt.want)},
				))
			}
		})
	}
}

// Whatever the edit, the text of the result is always the new text.
func TestApplyTextIsAlwaysAfter(t *testing.T) {
	d := Doc{Paras: []Para{
		{Kind: KindHeading, Level: 1, Text: "Capítulo"},
		{Text: "La lluvia no paraba.", Spans: []Span{{3, 9, Italic}}},
		{},
		{Kind: KindQuote, Text: "ñandú"},
	}}
	afters := []string{
		"", "x", "Capítulo\nLa lluvia no paraba.\n\nñandú",
		"Capítulo 1\nLa lluvia no paraba.\n\nñandú",
		"Capítulo\nLa\nlluvia\nno paraba.\n\nñandú",
		"CapíLa lluvia no paraba.\n\nñandú",
		"Capítulo\nLa lluvia no paraba.\n\nñandúes\nnuevo",
	}

	for _, after := range afters {
		if got := d.Apply(after).Text(); got != after {
			t.Errorf("Apply(%q).Text() = %q", after, got)
		}
	}
}
