package output

import (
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
