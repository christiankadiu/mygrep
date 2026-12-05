package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"mygrep/internal/cli"
	"mygrep/internal/fileio"
	"mygrep/internal/output"
	"mygrep/internal/search"
)

const usage = "usage: mygrep [flags] PATTERN FILE"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	config, err := cli.Parse(args)
	if err != nil {
		if errors.Is(err, cli.ErrEmptyPattern) {
			fmt.Fprintln(stderr, "mygrep: empty pattern")
			return 2
		}

		fmt.Fprintln(stderr, usage)
		return 2
	}

	lines, err := fileio.ReadLines(config.FilePath)
	if err != nil {
		fmt.Fprintln(stderr, fileErrorMessage(config.FilePath, err))
		return 1
	}

	matches := search.FindLines(lines, config.Pattern, search.Options{
		IgnoreCase:  config.Options.IgnoreCase,
		InvertMatch: config.Options.InvertMatch,
	})
	if _, err := fmt.Fprint(stdout, formatMatches(matches, config.FilePath, config.Options)); err != nil {
		fmt.Fprintf(stderr, "mygrep: cannot write output: %v\n", err)
		return 1
	}

	return 0
}

func formatMatches(matches []search.Match, filePath string, options cli.Options) string {
	if options.ListFileOnly {
		return output.FileName(filePath, matches)
	}

	if options.CountOnly {
		return output.Count(matches)
	}

	if options.ShowLineNumbers {
		return output.WithLineNumbers(matches)
	}

	return output.Plain(matches)
}

func fileErrorMessage(path string, err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Sprintf("mygrep: cannot read %s: file does not exist", path)
	case errors.Is(err, os.ErrPermission):
		return fmt.Sprintf("mygrep: cannot read %s: permission denied", path)
	default:
		return fmt.Sprintf("mygrep: cannot read %s: %v", path, err)
	}
}
