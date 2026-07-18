package search

import (
	"reflect"
	"testing"
)

func TestFindLines(t *testing.T) {
	lines := []string{
		"ciao",
		"hello world",
		"pippo",
		"hello again",
	}

	got := FindLines(lines, "hello", Options{})
	want := []Match{
		{LineNumber: 2, Text: "hello world"},
		{LineNumber: 4, Text: "hello again"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matches = %#v, want %#v", got, want)
	}
}

func TestFindLinesWithoutMatches(t *testing.T) {
	lines := []string{"one", "two", "three"}

	got := FindLines(lines, "hello", Options{})
	if len(got) != 0 {
		t.Fatalf("matches = %#v, want empty slice", got)
	}
}

func TestFindLinesWithEmptyInput(t *testing.T) {
	got := FindLines(nil, "hello", Options{})
	if len(got) != 0 {
		t.Fatalf("matches = %#v, want empty slice", got)
	}
}

func TestFindLinesIgnoreCase(t *testing.T) {
	lines := []string{
		"Hello world",
		"HELLO again",
		"bye",
	}

	got := FindLines(lines, "hello", Options{IgnoreCase: true})
	want := []Match{
		{LineNumber: 1, Text: "Hello world"},
		{LineNumber: 2, Text: "HELLO again"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matches = %#v, want %#v", got, want)
	}
}

func TestFindLinesIsCaseSensitiveByDefault(t *testing.T) {
	lines := []string{"Hello world", "hello again"}

	got := FindLines(lines, "hello", Options{})
	want := []Match{
		{LineNumber: 2, Text: "hello again"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matches = %#v, want %#v", got, want)
	}
}
