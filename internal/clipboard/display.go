package clipboard

import "strings"

const displayLimit = 200

// Display returns a title for one row: newlines as ⏎, tabs as ⇥, and spaces
// at either end as ·, as Maccy shows special symbols, cut to a row's worth.
func Display(title string) string {
	runes := []rune(title)
	if len(runes) > displayLimit {
		runes = runes[:displayLimit]
	}
	s := string(runes)
	trimmed := strings.TrimLeft(s, " ")
	lead := len(s) - len(trimmed)
	s = trimmed
	trimmed = strings.TrimRight(s, " ")
	trail := len(s) - len(trimmed)
	s = strings.NewReplacer("\r\n", "⏎", "\n", "⏎", "\r", "⏎", "\t", "⇥").Replace(trimmed)
	return strings.Repeat("·", lead) + s + strings.Repeat("·", trail)
}
