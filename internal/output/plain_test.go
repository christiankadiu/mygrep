package output

import (
	"testing"

	"mygrep/internal/search"
)

func TestPlain(t *testing.T) {
	matches := []search.Match{
		{LineNumber: 2, Text: "hello world"},
		{LineNumber: 4, Text: "hello again"},
	}

	got := Plain(matches)
	want := "hello world\nhello again\n"

	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestPlainWithoutMatches(t *testing.T) {
	got := Plain(nil)
	if got != "" {
		t.Fatalf("output = %q, want empty string", got)
	}
}
