package doc

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// describePara shows a paragraph in one readable line.
func describePara(p Para) string {
	return fmt.Sprintf("Kind:%d Level:%d Align:%d Text:%q Spans:%s",
		p.Kind, p.Level, p.Align, p.Text, describe(p.Text, p.Spans))
}

// describeParas shows a list of paragraphs, one per line.
func describeParas(ps []Para) string {
	if len(ps) == 0 {
		return "(no paragraphs)"
	}
	var lines []string
	for i, p := range ps {
		lines = append(lines, fmt.Sprintf("%d) %s", i, describePara(p)))
	}
	return strings.Join(lines, "\n")
}

func TestWritePara(t *testing.T) {
	tests := []struct {
		name string
		para Para
		want string
	}{
		{"body", Para{Text: "hola"}, "hola"},
		{"body with style", Para{Text: "hola mundo", Spans: []Span{{5, 10, Bold}}}, "hola **mundo**"},
		{"body is escaped", Para{Text: "# no"}, `\# no`},

		{"heading 1", Para{Kind: KindHeading, Level: 1, Text: "Capítulo"}, "# Capítulo"},
		{"heading 3", Para{Kind: KindHeading, Level: 3, Text: "Sub"}, "### Sub"},
		{"heading with style", Para{Kind: KindHeading, Level: 2, Text: "La noche", Spans: []Span{{3, 8, Italic}}}, "## La *noche*"},

		{"quote", Para{Kind: KindQuote, Text: "cita"}, "> cita"},
		{"list item", Para{Kind: KindListItem, Text: "uno"}, "- uno"},

		{"empty paragraph", Para{}, "&nbsp;"},

		// alignment is not written here: Save writes it around the paragraph
		{"alignment is ignored", Para{Align: AlignCenter, Text: "hola"}, "hola"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := writePara(tt.para); got != tt.want {
				t.Error(report(
					[2]string{"para", describePara(tt.para)},
					[2]string{"got", got},
					[2]string{"want", tt.want},
				))
			}
		})
	}
}

func TestFenceLine(t *testing.T) {
	tests := []struct {
		align Align
		want  string
	}{
		{AlignLeft, "::: left"},
		{AlignCenter, "::: center"},
		{AlignRight, "::: right"},
		{AlignJustify, "::: justify"},
		{AlignDefault, ":::"},
	}
	for _, tt := range tests {
		if got := fenceLine(tt.align); got != tt.want {
			t.Errorf("fenceLine(%d) = %q, want %q", tt.align, got, tt.want)
		}
	}
}

func TestSave(t *testing.T) {
	tests := []struct {
		name string
		doc  Doc
		want string
	}{
		{"empty document", Doc{}, ""},
		{"one paragraph", Doc{Paras: []Para{{Text: "hola"}}}, "hola\n"},
		{
			name: "paragraphs are separated by a blank line",
			doc:  Doc{Paras: []Para{{Text: "uno"}, {Text: "dos"}}},
			want: "uno\n\ndos\n",
		},
		{
			name: "empty paragraph",
			doc:  Doc{Paras: []Para{{Text: "uno"}, {}, {Text: "dos"}}},
			want: "uno\n\n&nbsp;\n\ndos\n",
		},
		{
			name: "aligned paragraph gets fence lines around it",
			doc:  Doc{Paras: []Para{{Text: "uno"}, {Align: AlignRight, Text: "dos"}, {Text: "tres"}}},
			want: "uno\n\n::: right\n\ndos\n\n:::\n\ntres\n",
		},
		{
			name: "neighbors with the same alignment share one fence",
			doc:  Doc{Paras: []Para{{Align: AlignCenter, Text: "a"}, {Align: AlignCenter, Text: "b"}}},
			want: "::: center\n\na\n\nb\n\n:::\n",
		},
		{
			name: "a change of alignment closes one fence and opens another",
			doc:  Doc{Paras: []Para{{Align: AlignCenter, Text: "a"}, {Align: AlignRight, Text: "b"}}},
			want: "::: center\n\na\n\n:::\n\n::: right\n\nb\n\n:::\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(Save(tt.doc))
			if got != tt.want {
				t.Error(report(
					[2]string{"doc", describeParas(tt.doc.Paras)},
					[2]string{"got", fmt.Sprintf("%q", got)},
					[2]string{"want", fmt.Sprintf("%q", tt.want)},
				))
			}
		})
	}
}

// The most important test: saving a Doc and loading it back gives exactly
// the same Doc.
//
// Known limitation: an empty paragraph is always saved as a body paragraph,
// so an empty heading, quote or list item comes back as an empty body one.
func TestSaveRoundTrip(t *testing.T) {
	docs := []Doc{
		{},
		{Paras: []Para{{Text: "hola"}}},
		{Paras: []Para{{Text: "uno"}, {}, {}, {Text: "dos"}}},
		{Paras: []Para{
			{Kind: KindHeading, Level: 1, Align: AlignCenter, Text: "Capítulo 1"},
			{Align: AlignJustify, Text: "La lluvia no había parado en tres días.", Spans: []Span{{3, 9, Italic}}},
			{Align: AlignJustify, Text: "Marlowe encendió otro cigarrillo."},
			{},
			{Align: AlignRight, Text: "—Nadie viene esta noche —dijo."},
			{Kind: KindQuote, Text: "una cita con **asteriscos**", Spans: []Span{{9, 12, Bold}}},
			{Kind: KindListItem, Text: "uno"},
			{Kind: KindListItem, Text: "dos", Spans: []Span{{0, 3, Bold | Italic}}},
			{Kind: KindHeading, Level: 2, Text: "# no es un título doble"},
			{Text: "::: center"},
			{Text: "1. no es una lista"},
			{Text: "a & b, 5*3, [x], <y>"},
		}},
	}

	for i, d := range docs {
		saved := Save(d)
		got := Load(saved)
		if !reflect.DeepEqual(got.Paras, d.Paras) {
			t.Error(report(
				[2]string{"doc", fmt.Sprintf("#%d", i)},
				[2]string{"1. original", describeParas(d.Paras)},
				[2]string{"2. saved as", strings.TrimRight(string(saved), "\n")},
				[2]string{"3. loads as", describeParas(got.Paras)},
			))
		}
	}
}
