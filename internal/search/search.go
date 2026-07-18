package search

import "strings"

func FindLines(lines []string, pattern string) []Match {
	var matches []Match

	for i, line := range lines {
		if strings.Contains(line, pattern) {
			matches = append(matches, Match{
				LineNumber: i + 1,
				Text:       line,
			})
		}
	}

	return matches
}
