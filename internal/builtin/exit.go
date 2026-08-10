package builtin

import (
	"fmt"
	"os"
)

type Exit struct {
	BuiltinCommand

	*CommandHistory
}

func (e *Exit) Run() error {
	if err := e.CommandHistory.AppendToHistoryFile(); err != nil {
		fmt.Fprintf(e.Stderr, "exit: failed to append to history file: %s", err.Error())
		return err
	}

	os.Exit(0)

	return nil
}
