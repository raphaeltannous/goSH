package builtin

import (
	"errors"
	"fmt"
	"io"
)

var (
	CompleteNotRegisteredError = errors.New("complete path not registered for executable")
)

type Complete BuiltinCommand

var completePaths = make(map[string]string)

func CompletePath(executable string) (string, error) {
	if path, ok := completePaths[executable]; ok {
		return path, nil
	}

	return "", CompleteNotRegisteredError
}

func (c *Complete) Run() error {
	defer func() {
		if c.IsPiped {
			io.Copy(io.Discard, c.Stdin)
		}
	}()

	if len(c.Args) == 0 {
		return nil
	}

	switch c.Args[0] {
	case "-p":
		for _, argument := range c.Args[1:] {
			if path, ok := completePaths[argument]; ok {
				fmt.Fprintf(c.Stdout, "complete -C '%s' %s\n", path, argument)
			} else {
				fmt.Fprintf(c.Stderr, "complete: %s: no completion specification\n", argument)
			}
		}
	case "-C":
		path, command := c.Args[1], c.Args[2]
		completePaths[command] = path
	case "-r":
		delete(completePaths, c.Args[1])
	}

	return nil
}
