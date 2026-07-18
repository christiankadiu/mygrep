package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesBenchmarkData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")

	err := run(path, 5, "hello", 2)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}

	want := strings.Join([]string{
		"regular line 1",
		"line 2 contains hello",
		"regular line 3",
		"line 4 contains hello",
		"regular line 5",
		"",
	}, "\n")

	if string(data) != want {
		t.Fatalf("data = %q, want %q", string(data), want)
	}
}

func TestRunRejectsNegativeLineCount(t *testing.T) {
	err := run(filepath.Join(t.TempDir(), "large.txt"), -1, "hello", 10)
	if err == nil {
		t.Fatal("error = nil, want error")
	}
}

func TestRunRejectsEmptyPattern(t *testing.T) {
	err := run(filepath.Join(t.TempDir(), "large.txt"), 10, "", 10)
	if err == nil {
		t.Fatal("error = nil, want error")
	}
}

func TestRunRejectsInvalidMatchInterval(t *testing.T) {
	err := run(filepath.Join(t.TempDir(), "large.txt"), 10, "hello", 0)
	if err == nil {
		t.Fatal("error = nil, want error")
	}
}
