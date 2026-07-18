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
}

func Parse(args []string) (Config, error) {
	if len(args) != 2 {
		return Config{}, ErrInvalidArgumentCount
	}

	if strings.TrimSpace(args[0]) == "" {
		return Config{}, ErrEmptyPattern
	}

	return Config{
		Pattern:  args[0],
		FilePath: args[1],
	}, nil
}
