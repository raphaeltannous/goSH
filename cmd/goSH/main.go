package main

import (
	"os"
)

func main() {
	command := NewCommandPrompt(
		"$ ",

		os.Stdin,
		os.Stdin.Fd(),

		os.Stdout,
		os.Stdout.Fd(),

		os.Stderr,
		os.Stderr.Fd(),
	)

	command.Listen()
}
