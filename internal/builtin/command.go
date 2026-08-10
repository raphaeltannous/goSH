package builtin

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
)

type Command struct {
	Cmd []rune

	Execution *exec.Cmd

	IsPiped    bool
	Pipe       *Command
	PipeWriter *io.PipeWriter
	wg         *sync.WaitGroup

	defaultStdin io.Reader
	stdin        io.Reader

	defaultStdout io.Writer
	stdout        io.Writer

	defaultStderr io.Writer
	stderr        io.Writer
}

func NewCommand(
	stdin io.Reader,
	stdout, stderr io.Writer,
	wg *sync.WaitGroup,
) *Command {
	return &Command{
		defaultStdin: stdin,
		stdin:        stdin,

		defaultStdout: stdout,
		stdout:        stdout,

		defaultStderr: stderr,
		stderr:        stderr,

		wg: wg,
	}
}

func (c *Command) ResetCommand() {
	c.Cmd = c.Cmd[:0]

	c.stdin = c.defaultStdin
	c.stdout = c.defaultStdout
	c.stderr = c.defaultStderr
}

func (c *Command) Execute(backgroundJobs *BackgroundJobs, commandHistory *CommandHistory) {
	executable, arguments := c.ParseCommand()

	if !c.IsPiped {
		commandHistory.Add(c.Cmd)
	}

	arguments = c.ExtractPipe(arguments)
	if c.Pipe != nil {
		c.Pipe.Execute(backgroundJobs, commandHistory)
	}
	arguments = c.UpdateStdoutAndStderr(arguments)
	arguments = c.ExtractVariables(arguments)

	isBackground := false
	if len(arguments) > 0 {
		switch arguments[len(arguments)-1] {
		case "":
			arguments = arguments[:len(arguments)-1]
		case "&":
			isBackground = true
			arguments = arguments[:len(arguments)-1]
		}
	}

	var commandHandler CommandRunner
	if slices.Contains(Builtins, executable) {
		isBackground = false

		switch executable {
		case "complete":
			commandHandler = &Complete{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		case "exit":
			commandHandler = &Exit{
				BuiltinCommand: BuiltinCommand{
					IsPiped: c.IsPiped,
					Args:    arguments,
					Stdin:   c.stdin,
					Stdout:  c.stdout,
					Stderr:  c.stderr,
				},
				CommandHistory: commandHistory,
			}
		case "echo":
			commandHandler = &Echo{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		case "type":
			commandHandler = &Type{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		case "cd":
			commandHandler = &Cd{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		case "pwd":
			commandHandler = &Pwd{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		case "jobs":
			commandHandler = &Jobs{
				BuiltinCommand: BuiltinCommand{
					IsPiped: c.IsPiped,
					Args:    arguments,
					Stdin:   c.stdin,
					Stdout:  c.stdout,
					Stderr:  c.stderr,
				},
				bgJobs: backgroundJobs,
			}
		case "history":
			commandHandler = &History{
				BuiltinCommand: BuiltinCommand{
					IsPiped: c.IsPiped,
					Args:    arguments,
					Stdin:   c.stdin,
					Stdout:  c.stdout,
					Stderr:  c.stderr,
				},
				CommandHistory: commandHistory,
			}
		case "declare":
			commandHandler = &Declare{
				IsPiped: c.IsPiped,
				Args:    arguments,
				Stdin:   c.stdin,
				Stdout:  c.stdout,
				Stderr:  c.stderr,
			}
		}
	} else if executable != "" {
		if _, err := exec.LookPath(executable); err == nil {
			cmd := exec.Command(executable, arguments...)
			cmd.Stdin = c.stdin
			cmd.Stdout = c.stdout
			cmd.Stderr = c.stderr

			commandHandler = cmd
			c.Execution = cmd
		} else {
			commandHandler = &CommandNotFound{
				IsPiped: c.IsPiped,
				Args:    []string{executable},
				Stdin:   c.defaultStdin,
				Stdout:  c.defaultStdout,
				Stderr:  c.defaultStderr,
			}
		}
	} else {
		commandHandler = &CommandNotFound{
			IsPiped: c.IsPiped,
			Args:    []string{executable},
			Stdin:   c.defaultStdin,
			Stdout:  c.defaultStdout,
			Stderr:  c.defaultStderr,
		}
	}

	if isBackground {
		processId := make(chan int)
		backgroundId := make(chan int)

		go backgroundJobs.Execute(c, processId, backgroundId)

		pid := <-processId
		bid := <-backgroundId
		fmt.Fprintf(c.defaultStdout, "[%d] %d\n", bid, pid)
	} else if c.Pipe != nil || c.IsPiped {
		c.wg.Go(func() {
			commandHandler.Run()
			if c.PipeWriter != nil {
				c.PipeWriter.Close()
			}
		})

		if !c.IsPiped {
			c.wg.Wait()
		}
	} else {
		_ = commandHandler.Run()
	}
}

func (c *Command) ParseCommand() (executable string, arguments []string) {
	c.Cmd = []rune(strings.ReplaceAll(string(c.Cmd), "''", ""))

	// Append ' ' for the loop to run one more time.
	c.Cmd = append(c.Cmd, ' ')
	defer func() {
		c.Cmd = c.Cmd[:len(c.Cmd)-1]
	}()
	N := len(c.Cmd)

	executable = ""
	arguments = make([]string, 0)

	i := 0
	var current strings.Builder
	isSingleQuote := false
	isDoubleQuote := false

OuterLoop:
	for i < N {
		char := rune(c.Cmd[i])
		switch char {
		case '\\':
			if isSingleQuote {
				current.WriteRune(char)
				i++
				continue OuterLoop
			}

			current.WriteRune(c.Cmd[i+1])
			i++
		case '"':
			if isSingleQuote {
				current.WriteRune(char)
				i++
				continue OuterLoop
			}

			if isDoubleQuote && c.Cmd[i+1] == ' ' {
				if executable == "" {
					executable = current.String()
				} else {
					arguments = append(arguments, current.String())
				}
				current.Reset()
			}

			isDoubleQuote = !isDoubleQuote
		case '\'':
			if isDoubleQuote {
				current.WriteRune(char)
				i++
				continue OuterLoop
			}

			if isSingleQuote {
				if executable == "" {
					executable = current.String()
				} else {
					arguments = append(arguments, current.String())
				}
				current.Reset()
			}

			isSingleQuote = !isSingleQuote
		case ' ':
			if isSingleQuote || isDoubleQuote {
				current.WriteRune(char)
				i++
				continue OuterLoop
			}

			if current.Len() == 0 && i < N-2 {
				i++
				continue OuterLoop
			}

			if executable == "" {
				executable = current.String()
			} else {
				arguments = append(arguments, current.String())
			}
			current.Reset()
		default:
			current.WriteRune(char)
		}

		i++
	}

	return
}

func (c *Command) ExtractPipe(arguments []string) []string {
	index := slices.Index(arguments, "|")
	if index == -1 {
		return arguments
	}

	newArguments := make([]string, index)
	copy(newArguments, arguments)

	pReader, pWriter := io.Pipe()
	c.stdout = pWriter
	newCommand := NewCommand(pReader, c.defaultStdout, c.defaultStderr, c.wg)
	newCommand.Cmd = []rune(strings.Join(arguments[index+1:], " "))
	newCommand.IsPiped = true
	c.PipeWriter = pWriter
	c.Pipe = newCommand

	return newArguments
}

func (c *Command) UpdateStdoutAndStderr(arguments []string) []string {
	newArguments := make([]string, 0, len(arguments))

	isStdoutRedirect := false
	isStdoutAppend := false

	isStderrRedirect := false
	isStderrAppend := false

	for _, token := range arguments {
		switch token {
		case ">", "1>", ">>", "1>>":
			isStdoutRedirect = true
			if token == ">>" || token == "1>>" {
				isStderrAppend = true
			}
		case "2>", "2>>":
			isStderrRedirect = true
			if token == "2>>" {
				isStderrAppend = true
			}
		default:
			switch {
			case isStdoutRedirect, isStderrRedirect:
				if !isStdoutRedirect && !isStderrRedirect {
					break
				}

				if isStdoutRedirect && isStderrRedirect {
					fmt.Println("parse error")
					os.Exit(1)
				}

				flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
				if isStdoutAppend || isStderrAppend {
					flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
				}

				redirectFile, err := os.OpenFile(token, flag, 0644)
				if err != nil {
					fmt.Fprintln(os.Stderr, "failed to open file for writing/append.")
					os.Exit(1)
				}

				if isStdoutRedirect {
					c.stdout = redirectFile
				} else {
					c.stderr = redirectFile
				}

				isStdoutRedirect = false
				isStdoutAppend = false
				isStderrRedirect = false
				isStderrAppend = false
			default:
				newArguments = append(newArguments, token)
			}
		}
	}

	return newArguments
}

func (c *Command) ExtractVariables(arguments []string) []string {
	for i, argument := range arguments {
		var current strings.Builder

		isDollar := false
		isVariable := false
		var variable strings.Builder
		for i := 0; i < len(argument); i++ {
			switch {
			case isVariable:
				if argument[i] == '}' {
					isDollar = false
					isVariable = false
					current.WriteString(declaredVariables[variable.String()])
					variable.Reset()
				} else {
					variable.WriteByte(argument[i])
				}
			case isDollar:
				if argument[i] == '{' && variable.Len() == 0 {
					isVariable = true
				} else {
					variable.WriteByte(argument[i])
				}
			default:
				switch argument[i] {
				case '$':
					isDollar = true
				default:
					if isDollar {
						current.WriteByte('$')
						isDollar = false
					}

					current.WriteByte(argument[i])
				}
			}
		}

		if isDollar {
			isDollar = false
			current.WriteString(declaredVariables[variable.String()])
			variable.Reset()
		}

		arguments[i] = current.String()
	}

	arguments = slices.DeleteFunc(arguments, func(argument string) bool {
		return argument == ""
	})

	return arguments
}
