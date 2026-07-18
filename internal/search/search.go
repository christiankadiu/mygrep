package search

import "strings"

type Options struct {
	IgnoreCase  bool
	InvertMatch bool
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

		matched := strings.Contains(haystack, needle)
		if options.InvertMatch {
			matched = !matched
		}

		if matched {
			matches = append(matches, Match{
				LineNumber: i + 1,
				Text:       line,
			})
		}
	}

	return matches
}
