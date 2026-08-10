package builtin

import (
	"fmt"
	"io"
	"strings"
)

type Echo BuiltinCommand

func (e *Echo) Run() error {
	defer func() {
		if e.IsPiped {
			io.Copy(io.Discard, e.Stdin)
		}
	}()

	fmt.Fprintf(e.Stdout, "%s\n", strings.Join(e.Args, " "))

	return nil
}
