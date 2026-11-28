package doc

import (
	"reflect"
	"slices"
	"testing"
)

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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := segments(tt.text, tt.spans); !slices.Equal(got, tt.want) {
				t.Errorf("segments(%q, %v)\n got  %v\n want %v", tt.text, tt.spans, got, tt.want)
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
			if got := writeInline(tt.text, tt.spans); got != tt.want {
				t.Errorf("writeInline(%q, %v) = %q, want %q", tt.text, tt.spans, got, tt.want)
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
		if !reflect.DeepEqual(got, want) {
			t.Errorf("text %q with %v, written as %q, loads as %+v", tt.text, tt.spans, md, got)
		}
	}
}
