package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunPrintsMatchingLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.txt")
	content := "ciao\nhello world\npippo\nhello again\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"hello", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "hello world\nhello again\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunRejectsMissingArguments(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	want := usage + "\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunRejectsEmptyPattern(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"", "file.txt"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	want := "mygrep: empty pattern\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunReportsMissingFile(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	path := filepath.Join(t.TempDir(), "missing.txt")

	code := run([]string{"hello", path}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	want := "mygrep: cannot read " + path + ": file does not exist\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestFileErrorMessageForPermissionDenied(t *testing.T) {
	got := fileErrorMessage("file.txt", os.ErrPermission)
	want := "mygrep: cannot read file.txt: permission denied"

	if got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}
}
