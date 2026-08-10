package builtin

import (
	"fmt"
	"io"
)

type CommandNotFound BuiltinCommand

func (c *CommandNotFound) Run() error {
	defer func() {
		if c.IsPiped {
			io.Copy(io.Discard, c.Stdin)
		}
	}()

	fmt.Fprintf(c.Stderr, "%s: command not found\n", c.Args[0])

	return nil
}
