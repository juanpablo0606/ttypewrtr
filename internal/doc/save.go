package doc

import "strings"

// escapeText writes text so that, in a markdown file, it is read back as
// exactly the same text and never as markdown symbols.
func escapeText(text string) string {
	r := []rune(text)
	var b strings.Builder

	digits := 0
	for digits < len(r) && r[digits] >= '0' && r[digits] <= '9' {
		digits++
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

	}
	return b.String()
}
