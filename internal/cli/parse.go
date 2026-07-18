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
}

func Parse(args []string) (Config, error) {
	options := Options{}

	if len(args) > 0 && args[0] == "-n" {
		options.ShowLineNumbers = true
		args = args[1:]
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
