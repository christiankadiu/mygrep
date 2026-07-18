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
