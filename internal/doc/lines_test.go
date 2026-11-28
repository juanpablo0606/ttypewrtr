package doc

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// describeLines shows each line with its spans, one line per row.
func describeLines(lines []string, spans [][]Span) string {
	var rows []string
	for i, line := range lines {
		var s []Span
		if i < len(spans) {
			s = spans[i]
		}
		rows = append(rows, fmt.Sprintf("%d) %q %s", i, line, describe(line, s)))
	}
	return strings.Join(rows, "\n")
}

func TestFlatten(t *testing.T) {
	tests := []struct {
		name      string
		doc       Doc
		wantText  string
		wantSpans []Span
	}{
		{"empty document", Doc{}, "", nil},
		{"one paragraph", Doc{Paras: []Para{
			{Text: "hola mundo", Spans: []Span{{5, 10, Bold}}},
		}}, "hola mundo", []Span{{5, 10, Bold}}},
		{"second paragraph's spans move by the first line and its line break", Doc{Paras: []Para{
			{Text: "uno", Spans: []Span{{0, 3, Bold}}},
			{Text: "dos", Spans: []Span{{0, 3, Italic}}},
		}}, "uno\ndos", []Span{{0, 3, Bold}, {4, 7, Italic}}},
		{"empty paragraph in the middle", Doc{Paras: []Para{
			{Text: "uno"},
			{},
			{Text: "dos", Spans: []Span{{1, 2, Code}}},
		}}, "uno\n\ndos", []Span{{6, 7, Code}}},
		{"accents count as bytes", Doc{Paras: []Para{
			{Text: "canción"},
			{Text: "ñandú", Spans: []Span{{0, 7, Bold}}},
		}}, "canción\nñandú", []Span{{9, 16, Bold}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotText, gotSpans := tt.doc.flatten()
			if gotText != tt.wantText || !slices.Equal(gotSpans, tt.wantSpans) {
				t.Error(report(
					[2]string{"doc", describeParas(tt.doc.Paras)},
					[2]string{"got", fmt.Sprintf("%q %s", gotText, describe(gotText, gotSpans))},
					[2]string{"want", fmt.Sprintf("%q %s", tt.wantText, describe(tt.wantText, tt.wantSpans))},
				))
			}
		})
	}
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		spans     []Span
		wantLines []string
		wantSpans [][]Span
	}{
		{"empty text: one empty line", "", nil, []string{""}, [][]Span{nil}},
		{"one line", "hola", []Span{{0, 4, Bold}}, []string{"hola"}, [][]Span{{{0, 4, Bold}}}},
		{"span on the second line starts at 0 of that line", "uno\ndos", []Span{{4, 7, Italic}},
			[]string{"uno", "dos"}, [][]Span{nil, {{0, 3, Italic}}}},
		{"span that crosses a line break is cut in two", "uno\ndos", []Span{{1, 6, Bold}},
			[]string{"uno", "dos"}, [][]Span{{{1, 3, Bold}}, {{0, 2, Bold}}}},
		{"span that ends right at the line break", "uno\ndos", []Span{{0, 3, Bold}},
			[]string{"uno", "dos"}, [][]Span{{{0, 3, Bold}}, nil}},
		{"span over only the line break disappears", "uno\ndos", []Span{{3, 4, Bold}},
			[]string{"uno", "dos"}, [][]Span{nil, nil}},
		{"empty line in the middle", "uno\n\ndos", []Span{{5, 8, Code}},
			[]string{"uno", "", "dos"}, [][]Span{nil, nil, {{0, 3, Code}}}},
		{"span across three lines", "a\nb\nc", []Span{{0, 5, Italic}},
			[]string{"a", "b", "c"}, [][]Span{{{0, 1, Italic}}, {{0, 1, Italic}}, {{0, 1, Italic}}}},
		{"accents", "canción\nñandú", []Span{{9, 16, Bold}},
			[]string{"canción", "ñandú"}, [][]Span{nil, {{0, 7, Bold}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLines, gotSpans := splitLines(tt.text, tt.spans)
			if !slices.Equal(gotLines, tt.wantLines) || !reflect.DeepEqual(gotSpans, tt.wantSpans) {
				t.Error(report(
					[2]string{"text", fmt.Sprintf("%q %s", tt.text, describe(tt.text, tt.spans))},
					[2]string{"got", describeLines(gotLines, gotSpans)},
					[2]string{"want", describeLines(tt.wantLines, tt.wantSpans)},
				))
			}
		})
	}
}

// flatten and splitLines are opposites: splitting what flatten gives must
// give back the text and spans of every paragraph.
func TestFlattenSplitRoundTrip(t *testing.T) {
	d := Doc{Paras: []Para{
		{Text: "Capítulo 1", Spans: []Span{{0, 11, Bold}}},
		{},
		{Text: "La lluvia no paraba.", Spans: []Span{{3, 9, Italic}, {13, 19, Bold}}},
		{Text: "ñandú"},
	}}

	text, spans := d.flatten()
	lines, lineSpans := splitLines(text, spans)

	if len(lines) != len(d.Paras) {
		t.Fatalf("got %d lines, want %d", len(lines), len(d.Paras))
	}
	for i, p := range d.Paras {
		if lines[i] != p.Text || !slices.Equal(lineSpans[i], p.Spans) {
			t.Error(report(
				[2]string{"line", fmt.Sprintf("%d", i)},
				[2]string{"got", fmt.Sprintf("%q %s", lines[i], describe(lines[i], lineSpans[i]))},
				[2]string{"want", fmt.Sprintf("%q %s", p.Text, describe(p.Text, p.Spans))},
			))
		}
	}
}
