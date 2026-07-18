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

func TestWithLineNumbers(t *testing.T) {
	matches := []search.Match{
		{LineNumber: 2, Text: "hello world"},
		{LineNumber: 4, Text: "hello again"},
	}

	got := WithLineNumbers(matches)
	want := "2: hello world\n4: hello again\n"

	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestWithLineNumbersWithoutMatches(t *testing.T) {
	got := WithLineNumbers(nil)
	if got != "" {
		t.Fatalf("output = %q, want empty string", got)
	}
}

func TestCount(t *testing.T) {
	matches := []search.Match{
		{LineNumber: 2, Text: "hello world"},
		{LineNumber: 4, Text: "hello again"},
	}

	got := Count(matches)
	want := "2\n"

	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestCountWithoutMatches(t *testing.T) {
	got := Count(nil)
	want := "0\n"

	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestFileName(t *testing.T) {
	matches := []search.Match{
		{LineNumber: 2, Text: "hello world"},
	}

	got := FileName("file.txt", matches)
	want := "file.txt\n"

	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestFileNameWithoutMatches(t *testing.T) {
	got := FileName("file.txt", nil)
	if got != "" {
		t.Fatalf("output = %q, want empty string", got)
	}
}
