package cli

import "errors"

var ErrInvalidArgumentCount = errors.New("expected pattern and file")

type Config struct {
	Pattern  string
	FilePath string
}

func Parse(args []string) (Config, error) {
	if len(args) != 2 {
		return Config{}, ErrInvalidArgumentCount
	}

	return Config{
		Pattern:  args[0],
		FilePath: args[1],
	}, nil
}
