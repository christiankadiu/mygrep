package output

import (
	"fmt"
	"strings"

	"mygrep/internal/search"
)

func Plain(matches []search.Match) string {
	var builder strings.Builder

	for _, match := range matches {
		builder.WriteString(match.Text)
		builder.WriteByte('\n')
	}

	return builder.String()
}

func WithLineNumbers(matches []search.Match) string {
	var builder strings.Builder

	for _, match := range matches {
		fmt.Fprintf(&builder, "%d: %s\n", match.LineNumber, match.Text)
	}

	return builder.String()
}

func Count(matches []search.Match) string {
	return fmt.Sprintf("%d\n", len(matches))
}
