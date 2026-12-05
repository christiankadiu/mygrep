package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRunReportsOutputError(t *testing.T) {
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	var stderr bytes.Buffer
	if code := run([]string{"hello", fixturePath(t, "basic.txt")}, writer, &stderr); code != 1 || stderr.Len() == 0 {
		t.Fatalf("write error: code = %d, stderr = %q", code, stderr.String())
	}
}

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

func TestRunWithBasicFixture(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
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

func TestRunWithLineNumberFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-n", "hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "2: hello world\n4: hello again\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCaseInsensitiveFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-i", "hello", fixturePath(t, "mixed-case.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "Hello world\nhello again\nHELLO THERE\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithLineNumberAndCaseInsensitiveFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-n", "-i", "hello", fixturePath(t, "mixed-case.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "1: Hello world\n2: hello again\n3: HELLO THERE\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithInvertMatchFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-v", "hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "ciao\npippo\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCaseInsensitiveInvertMatchFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-i", "-v", "hello", fixturePath(t, "mixed-case.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "bye\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCountOnlyFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-c", "hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "2\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCountOnlyAndInvertMatchFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-c", "-v", "hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "2\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCountOnlyAndCaseInsensitiveFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-c", "-i", "hello", fixturePath(t, "mixed-case.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "3\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithCountOnlyAndLineNumberFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-c", "-n", "hello", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "2\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithListFileOnlyFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	path := fixturePath(t, "basic.txt")

	code := run([]string{"-l", "hello", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := path + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithListFileOnlyFlagWithoutMatches(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	path := fixturePath(t, "basic.txt")

	code := run([]string{"-l", "missing", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithListFileOnlyAndCaseInsensitiveFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	path := fixturePath(t, "mixed-case.txt")

	code := run([]string{"-l", "-i", "hello", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := path + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithListFileOnlyAndCountOnlyFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	path := fixturePath(t, "basic.txt")

	code := run([]string{"-l", "-c", "hello", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := path + "\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithAbsentPattern(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"missing", fixturePath(t, "basic.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithEmptyFixture(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"hello", fixturePath(t, "empty.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty string", stdout.String())
	}

	if stderr.String() != "" {
		t.Fatalf("stderr = %q, want empty string", stderr.String())
	}
}

func TestRunWithSingleLineFixture(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"hello", fixturePath(t, "single-line.txt")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	want := "hello world\n"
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

func fixturePath(t *testing.T, name string) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test file path")
	}

	return filepath.Join(filepath.Dir(file), "..", "..", "tests", "fixtures", name)
}
