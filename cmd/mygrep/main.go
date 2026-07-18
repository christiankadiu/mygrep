package main

import (
	"fmt"
	"os"
)

const usage = "usage: mygrep PATTERN FILE"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}

	return 0
}
