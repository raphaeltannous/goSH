package builtin

import (
	"fmt"
	"io"
	"os"
)

type Pwd BuiltinCommand

func (p *Pwd) Run() error {
	defer func() {
		if p.IsPiped {
			io.Copy(io.Discard, p.Stdin)
		}
	}()

	currentPath, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(p.Stderr, "failed to get working directory")
	}

	fmt.Fprintf(p.Stdout, "%s\n", currentPath)

	return nil
}
