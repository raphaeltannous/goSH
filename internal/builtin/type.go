package builtin

import (
	"fmt"
	"io"
	"os/exec"
	"slices"
)

type Type BuiltinCommand

func (t *Type) Run() error {
	defer func() {
		// Discard stdin to avoid deadlock when piped.
		if t.IsPiped {
			io.Copy(io.Discard, t.Stdin)
		}
	}()

	for _, command := range t.Args {
		if slices.Contains(Builtins, command) {
			fmt.Fprintf(t.Stdout, "%s is a shell builtin\n", command)
		} else {
			if path, err := exec.LookPath(command); err == nil {
				fmt.Fprintf(t.Stdout, "%s is %s\n", command, path)
				return nil
			}

			fmt.Fprintf(t.Stderr, "%s: not found\n", command)
		}
	}

	return nil
}
