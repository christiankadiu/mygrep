package search

import "strings"

type Options struct {
	IgnoreCase bool
}

func FindLines(lines []string, pattern string, options Options) []Match {
	var matches []Match

	needle := pattern
	if options.IgnoreCase {
		needle = strings.ToLower(pattern)
	}

	for i, line := range lines {
		haystack := line
		if options.IgnoreCase {
			haystack = strings.ToLower(line)
		}

		if strings.Contains(haystack, needle) {
			matches = append(matches, Match{
				LineNumber: i + 1,
				Text:       line,
			})
		}
	}

	return matches
}
