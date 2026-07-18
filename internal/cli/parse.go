package cli

import (
	"errors"
	"strings"
)

var ErrInvalidArgumentCount = errors.New("expected pattern and file")
var ErrEmptyPattern = errors.New("empty pattern")

type Config struct {
	Pattern  string
	FilePath string
	Options  Options
}

type Options struct {
	ShowLineNumbers bool
	IgnoreCase      bool
	InvertMatch     bool
	CountOnly       bool
	ListFileOnly    bool
}

func Parse(args []string) (Config, error) {
	options := Options{}

parseFlags:
	for len(args) > 0 {
		switch args[0] {
		case "-n":
			options.ShowLineNumbers = true
			args = args[1:]
		case "-i":
			options.IgnoreCase = true
			args = args[1:]
		case "-v":
			options.InvertMatch = true
			args = args[1:]
		case "-c":
			options.CountOnly = true
			args = args[1:]
		case "-l":
			options.ListFileOnly = true
			args = args[1:]
		default:
			break parseFlags
		}
	}

	if len(args) != 2 {
		return Config{}, ErrInvalidArgumentCount
	}

	if strings.TrimSpace(args[0]) == "" {
		return Config{}, ErrEmptyPattern
	}

	return Config{
		Pattern:  args[0],
		FilePath: args[1],
		Options:  options,
	}, nil
}
