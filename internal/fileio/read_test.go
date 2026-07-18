package fileio

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadLines(t *testing.T) {
	path := writeFile(t, "sample.txt", "one\ntwo\nthree\n")

	got, err := ReadLines(path)
	if err != nil {
		t.Fatalf("ReadLines returned error: %v", err)
	}

	want := []string{"one", "two", "three"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %#v, want %#v", got, want)
	}
}

func TestReadLinesWithoutTrailingNewline(t *testing.T) {
	path := writeFile(t, "sample.txt", "one\ntwo")

	got, err := ReadLines(path)
	if err != nil {
		t.Fatalf("ReadLines returned error: %v", err)
	}

	want := []string{"one", "two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %#v, want %#v", got, want)
	}
}

func TestReadLinesEmptyFile(t *testing.T) {
	path := writeFile(t, "empty.txt", "")

	got, err := ReadLines(path)
	if err != nil {
		t.Fatalf("ReadLines returned error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("lines = %#v, want empty slice", got)
	}
}

func TestReadLinesMissingFile(t *testing.T) {
	_, err := ReadLines(filepath.Join(t.TempDir(), "missing.txt"))
	if !os.IsNotExist(err) {
		t.Fatalf("error = %v, want missing file error", err)
	}
}

func writeFile(t *testing.T, name string, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	return path
}
