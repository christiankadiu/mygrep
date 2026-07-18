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

	got := FindLines(lines, "hello")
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

	got := FindLines(lines, "hello")
	if len(got) != 0 {
		t.Fatalf("matches = %#v, want empty slice", got)
	}
}

func TestFindLinesWithEmptyInput(t *testing.T) {
	got := FindLines(nil, "hello")
	if len(got) != 0 {
		t.Fatalf("matches = %#v, want empty slice", got)
	}
}
