package src

import (
	"strings"
	"unicode"
)

// NormalizeWhitespace collapses Unicode whitespace runs to single ASCII spaces.
func NormalizeWhitespace(text string) string {
	var result strings.Builder
	pendingSpace := false

	for _, r := range text {
		if unicode.IsSpace(r) {
			if result.Len() > 0 {
				pendingSpace = true
			}
			continue
		}

		if pendingSpace {
			result.WriteByte(' ')
			pendingSpace = false
		}
		result.WriteRune(r)
	}

	return result.String()
}
