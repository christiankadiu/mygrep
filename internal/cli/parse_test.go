package cli

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse([]string{"hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if got.Options.ShowLineNumbers {
		t.Fatal("ShowLineNumbers = true, want false")
	}

	if got.Options.IgnoreCase {
		t.Fatal("IgnoreCase = true, want false")
	}

	if got.Options.InvertMatch {
		t.Fatal("InvertMatch = true, want false")
	}

	if got.Options.CountOnly {
		t.Fatal("CountOnly = true, want false")
	}

	if got.Options.ListFileOnly {
		t.Fatal("ListFileOnly = true, want false")
	}
}

func TestParseLineNumberFlag(t *testing.T) {
	got, err := Parse([]string{"-n", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if !got.Options.ShowLineNumbers {
		t.Fatal("ShowLineNumbers = false, want true")
	}

	if got.Options.IgnoreCase {
		t.Fatal("IgnoreCase = true, want false")
	}

	if got.Options.InvertMatch {
		t.Fatal("InvertMatch = true, want false")
	}

	if got.Options.CountOnly {
		t.Fatal("CountOnly = true, want false")
	}
}

func TestParseCaseInsensitiveFlag(t *testing.T) {
	got, err := Parse([]string{"-i", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if !got.Options.IgnoreCase {
		t.Fatal("IgnoreCase = false, want true")
	}

	if got.Options.InvertMatch {
		t.Fatal("InvertMatch = true, want false")
	}

	if got.Options.CountOnly {
		t.Fatal("CountOnly = true, want false")
	}
}

func TestParseInvertMatchFlag(t *testing.T) {
	got, err := Parse([]string{"-v", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if !got.Options.InvertMatch {
		t.Fatal("InvertMatch = false, want true")
	}
}

func TestParseCountOnlyFlag(t *testing.T) {
	got, err := Parse([]string{"-c", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if !got.Options.CountOnly {
		t.Fatal("CountOnly = false, want true")
	}
}

func TestParseListFileOnlyFlag(t *testing.T) {
	got, err := Parse([]string{"-l", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if got.Pattern != "hello" {
		t.Fatalf("Pattern = %q, want %q", got.Pattern, "hello")
	}

	if got.FilePath != "file.txt" {
		t.Fatalf("FilePath = %q, want %q", got.FilePath, "file.txt")
	}

	if !got.Options.ListFileOnly {
		t.Fatal("ListFileOnly = false, want true")
	}
}

func TestParseCombinedFlags(t *testing.T) {
	got, err := Parse([]string{"-n", "-i", "-v", "-c", "-l", "hello", "file.txt"})
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if !got.Options.ShowLineNumbers {
		t.Fatal("ShowLineNumbers = false, want true")
	}

	if !got.Options.IgnoreCase {
		t.Fatal("IgnoreCase = false, want true")
	}

	if !got.Options.InvertMatch {
		t.Fatal("InvertMatch = false, want true")
	}

	if !got.Options.CountOnly {
		t.Fatal("CountOnly = false, want true")
	}

	if !got.Options.ListFileOnly {
		t.Fatal("ListFileOnly = false, want true")
	}
}

func TestParseRejectsMissingArguments(t *testing.T) {
	_, err := Parse([]string{"hello"})
	if !errors.Is(err, ErrInvalidArgumentCount) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidArgumentCount)
	}
}

func TestParseRejectsExtraArguments(t *testing.T) {
	_, err := Parse([]string{"hello", "file.txt", "extra"})
	if !errors.Is(err, ErrInvalidArgumentCount) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidArgumentCount)
	}
}

func TestParseRejectsEmptyPattern(t *testing.T) {
	_, err := Parse([]string{"", "file.txt"})
	if !errors.Is(err, ErrEmptyPattern) {
		t.Fatalf("error = %v, want %v", err, ErrEmptyPattern)
	}
}

func TestParseRejectsBlankPattern(t *testing.T) {
	_, err := Parse([]string{"  ", "file.txt"})
	if !errors.Is(err, ErrEmptyPattern) {
		t.Fatalf("error = %v, want %v", err, ErrEmptyPattern)
	}
}
