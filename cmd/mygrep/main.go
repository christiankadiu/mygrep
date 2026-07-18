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

const usage = "usage: mygrep PATTERN FILE"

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
		fmt.Fprintf(stderr, "mygrep: %v\n", err)
		return 1
	}

	matches := search.FindLines(lines, config.Pattern)
	fmt.Fprint(stdout, output.Plain(matches))

	return 0
}
