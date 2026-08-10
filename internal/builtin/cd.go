package builtin

import (
	"fmt"
	"io"
	"os"
)

type Cd BuiltinCommand

func (c *Cd) Run() error {
	defer func() {
		if c.IsPiped {
			io.Copy(io.Discard, c.Stdin)
		}
	}()

	if len(c.Args) == 0 {
		return nil
	}

	path := c.Args[0]
	if len(path) > 0 && path[0] == '~' {
		userHome, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(c.Stderr, "failed to get user home directory")
		}

		path = userHome + path[1:]
	}

	if err := os.Chdir(path); err != nil {
		fmt.Fprintf(c.Stderr, "cd: %s: No such file or directory\n", path)
	}

	return nil
}
