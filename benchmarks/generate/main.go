package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	outputPath := flag.String("out", "benchmarks/generated/large.txt", "output file")
	lines := flag.Int("lines", 1000000, "number of lines")
	pattern := flag.String("pattern", "hello", "search pattern")
	matchEvery := flag.Int("match-every", 10, "write one matching line every n lines")
	flag.Parse()

	if err := run(*outputPath, *lines, *pattern, *matchEvery); err != nil {
		fmt.Fprintf(os.Stderr, "benchgen: %v\n", err)
		os.Exit(1)
	}
}

func run(outputPath string, lines int, pattern string, matchEvery int) error {
	if lines < 0 {
		return fmt.Errorf("lines must be greater than or equal to zero")
	}

	if pattern == "" {
		return fmt.Errorf("pattern must not be empty")
	}

	if matchEvery <= 0 {
		return fmt.Errorf("match-every must be greater than zero")
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	if err := writeLines(file, lines, pattern, matchEvery); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func writeLines(file *os.File, lines int, pattern string, matchEvery int) error {
	writer := bufio.NewWriter(file)
	for i := 1; i <= lines; i++ {
		if i%matchEvery == 0 {
			if _, err := fmt.Fprintf(writer, "line %d contains %s\n", i, pattern); err != nil {
				return err
			}
			continue
		}

		if _, err := fmt.Fprintf(writer, "regular line %d\n", i); err != nil {
			return err
		}
	}

	return writer.Flush()
}
