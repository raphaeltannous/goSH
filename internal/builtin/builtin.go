package builtin

import (
	"io"
)

var Builtins = []string{
	"cd",
	"complete",
	"declare",
	"exit",
	"echo",
	"pwd",
	"type",
	"jobs",
	"history",
}

type CommandRunner interface {
	Run() error
}

type BuiltinCommand struct {
	IsPiped bool

	Args []string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}
