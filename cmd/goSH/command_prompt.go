package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"sync"

	"codeberg.org/raphaeltannous/goSH/internal/builtin"
	"codeberg.org/raphaeltannous/goSH/internal/completion"
	"golang.org/x/term"
)

// CommandPrompt
type CommandPrompt struct {
	prompt string

	oldTerminaState *term.State

	backgroundJobs *builtin.BackgroundJobs
	commandHistory *builtin.CommandHistory
	command        *builtin.Command

	isTabPressed         int
	executableCompletion *completion.Completion

	stdin   io.Reader
	stdinFd uintptr

	stdout   io.Writer
	stdoutFd uintptr

	stderr   io.Writer
	stderrFd uintptr
}

func NewCommandPrompt(
	prompt string,

	stdin io.Reader,
	stdinFd uintptr,

	stdout io.Writer,
	stdoutFd uintptr,

	stderr io.Writer,
	stderrFd uintptr,
) *CommandPrompt {
	command := builtin.NewCommand(
		stdin,
		stdout,
		stderr,
		new(sync.WaitGroup),
	)

	bgJobs := builtin.NewBackgroundJobs()

	executableCompletion := completion.NewCompletion()
	for _, builtin := range builtin.Builtins {
		executableCompletion.Add(builtin)
	}
	executableCompletion.PopulatePath()

	historyFile := os.Getenv("HISTFILE")
	commandHistory, err := builtin.NewCommandHistory(
		historyFile,
	)
	if err != nil {
		fmt.Fprintf(stdout, "failed to load histfile: %s", historyFile)
	}

	return &CommandPrompt{
		prompt: prompt,

		backgroundJobs:       bgJobs,
		commandHistory:       commandHistory,
		command:              command,
		executableCompletion: executableCompletion,

		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
	}
}

func (c *CommandPrompt) MakeRawMode() error {
	var err error
	c.oldTerminaState, err = term.MakeRaw(int(c.stdinFd))
	if err != nil {
		log.Fatal("failed to make terminal raw mode")
		return err
	}

	return nil
}

func (c *CommandPrompt) RevertMode() error {
	if err := term.Restore(int(c.stdinFd), c.oldTerminaState); err != nil {
		return err
	}

	return nil
}

func (c *CommandPrompt) Listen() error {
	if c.stdin == nil {
		return errors.New("no stdin is avialable")
	}

	if err := c.MakeRawMode(); err != nil {
		return err
	}
	defer c.RevertMode()

	reader := bufio.NewReader(c.stdin)

OuterLoop:
	for {
		fmt.Fprint(c.stdout, "\r")
		fmt.Fprint(c.stdout, c.prompt)

	InnerLoop:
		for {
			char, _, err := reader.ReadRune()
			if err != nil {
				log.Fatal("failed to read from stdin.")
				return err
			}

			if char != '\t' {
				c.isTabPressed = 0
			} else {
				c.isTabPressed++
			}

			switch char {
			case '\t':
				executable, arguments := c.command.ParseCommand()

				if len(arguments) == 0 {
					suggestions := c.executableCompletion.SuggestedWords(executable)
					lcp := completion.LongestCommonPrefix(suggestions)

					if len(suggestions) == 0 {
						fmt.Fprint(c.stdout, "\x07")
					} else if len(suggestions) == 1 {
						c.command.Cmd = []rune(suggestions[0] + " ")

						fmt.Fprint(c.stdout, "\r")
						fmt.Fprint(c.stdout, c.prompt)
						fmt.Fprint(c.stdout, string(c.command.Cmd))
					} else if lcp != executable {
						c.command.Cmd = []rune(lcp)

						fmt.Fprint(c.stdout, "\r")
						fmt.Fprint(c.stdout, c.prompt)
						fmt.Fprint(c.stdout, string(c.command.Cmd))
					} else {
						if c.isTabPressed == 1 {
							fmt.Fprint(c.stdout, "\x07")
						} else {
							fmt.Fprint(c.stdout, "\r\n")
							fmt.Fprintf(c.stdout, "%s\n\r", strings.Join(suggestions, " "))
							fmt.Fprint(c.stdout, c.prompt)
							fmt.Fprint(c.stdout, string(c.command.Cmd))

							c.isTabPressed = 0
						}
					}
				} else { // File Completion
					if completerPath, err := builtin.CompletePath(executable); err == nil {
						var commandOutput strings.Builder

						var word, previousWord string
						word = arguments[len(arguments)-1]
						if len(arguments) >= 2 {
							previousWord = arguments[len(arguments)-2]
						} else {
							previousWord = executable
						}
						cmd := exec.Command(completerPath, executable, word, previousWord)
						cmd.Stdout = &commandOutput
						cmd.Env = []string{
							fmt.Sprintf("COMP_LINE=%s", executable+" "+strings.Join(arguments, " ")),
							fmt.Sprintf("COMP_POINT=%d", len(executable+" "+strings.Join(arguments, " "))),
						}

						_ = cmd.Run()

						suggestions := strings.Split(commandOutput.String(), "\n")
						if len(suggestions) > 0 && suggestions[len(suggestions)-1] == "" {
							suggestions = suggestions[:len(suggestions)-1]
						}
						slices.Sort(suggestions)
						lcp := completion.LongestCommonPrefix(suggestions)

						if len(suggestions) == 0 {
							fmt.Fprint(c.stdout, "\x07")
						} else if len(suggestions) == 1 {
							suggestion := suggestions[0]

							c.command.Cmd = []rune(executable + " ")
							if len(arguments) > 1 {
								c.command.Cmd = append(c.command.Cmd, []rune(strings.Join(arguments[:len(arguments)-1], " "))...)
								c.command.Cmd = append(c.command.Cmd, ' ')
							}
							c.command.Cmd = append(c.command.Cmd, []rune(suggestion+" ")...)

							fmt.Fprint(c.stdout, "\r")
							fmt.Fprint(c.stdout, c.prompt)
							fmt.Fprint(c.stdout, string(c.command.Cmd))
						} else if lcp != arguments[len(arguments)-1] {
							suggestion := lcp

							c.command.Cmd = []rune(executable + " ")
							if len(arguments) > 1 {
								c.command.Cmd = append(c.command.Cmd, []rune(strings.Join(arguments[:len(arguments)-1], " "))...)
								c.command.Cmd = append(c.command.Cmd, ' ')
							}
							c.command.Cmd = append(c.command.Cmd, []rune(suggestion)...)

							fmt.Fprint(c.stdout, "\r")
							fmt.Fprint(c.stdout, c.prompt)
							fmt.Fprint(c.stdout, string(c.command.Cmd))
						} else {
							if c.isTabPressed == 1 {
								fmt.Fprint(c.stdout, "\x07")
							} else {
								fmt.Fprint(c.stdout, "\r\n")
								fmt.Fprintf(c.stdout, "%s\n\r", strings.Join(suggestions, " "))
								fmt.Fprint(c.stdout, c.prompt)
								fmt.Fprint(c.stdout, string(c.command.Cmd))

								c.isTabPressed = 0
							}
						}
					} else {
						fileCompletion := completion.NewCompletion()

						token := arguments[len(arguments)-1]
						tokenSplit := strings.Split(token, "/")
						searchDirectory := strings.Join(tokenSplit[:len(tokenSplit)-1], "/")
						if searchDirectory == "" {
							searchDirectory = "./"
						}

						fileCompletion.PopulateDirectory(searchDirectory)

						suggestions := fileCompletion.SuggestedWords(tokenSplit[len(tokenSplit)-1])
						lcp := completion.LongestCommonPrefix(suggestions)

						if len(suggestions) == 0 {
							fmt.Fprint(c.stdout, "\x07")
						} else if len(suggestions) == 1 {
							suggestion := path.Join(searchDirectory, suggestions[0])
							if suggestions[0][len(suggestions[0])-1] == '/' {
								suggestion += "/"
							}

							c.command.Cmd = []rune(executable + " ")
							if len(arguments) > 1 {
								c.command.Cmd = append(c.command.Cmd, []rune(strings.Join(arguments[:len(arguments)-1], " "))...)
								c.command.Cmd = append(c.command.Cmd, ' ')
							}
							c.command.Cmd = append(c.command.Cmd, []rune(suggestion)...)
							if suggestion[len(suggestion)-1] != '/' {
								c.command.Cmd = append(c.command.Cmd, ' ')
							}

							fmt.Fprint(c.stdout, "\r")
							fmt.Fprint(c.stdout, c.prompt)
							fmt.Fprint(c.stdout, string(c.command.Cmd))
						} else if lcp != tokenSplit[len(tokenSplit)-1] {
							suggestion := path.Join(searchDirectory, lcp)
							c.command.Cmd = []rune(executable + " ")
							if len(arguments) > 1 {
								c.command.Cmd = append(c.command.Cmd, []rune(strings.Join(arguments[:len(arguments)-1], " "))...)
								c.command.Cmd = append(c.command.Cmd, ' ')
							}
							c.command.Cmd = append(c.command.Cmd, []rune(suggestion)...)

							fmt.Fprint(c.stdout, "\r")
							fmt.Fprint(c.stdout, c.prompt)
							fmt.Fprint(c.stdout, string(c.command.Cmd))
						} else {
							if c.isTabPressed == 1 {
								fmt.Fprint(c.stdout, "\x07")
							} else {
								fmt.Fprint(c.stdout, "\r\n")
								fmt.Fprintf(c.stdout, "%s\n\r", strings.Join(suggestions, " "))
								fmt.Fprint(c.stdout, c.prompt)
								fmt.Fprint(c.stdout, string(c.command.Cmd))

								c.isTabPressed = 0
							}
						}
					}
				}

				continue InnerLoop
			case '\x7f':
				if len(c.command.Cmd) > 0 {
					c.command.Cmd = c.command.Cmd[:len(c.command.Cmd)-1]
					fmt.Fprint(c.stdout, "\b \b")
				}
			case '\r', '\n':
				fmt.Fprint(c.stdout, "\r\n")
				if err := c.RevertMode(); err != nil {
					return err
				}

				c.command.Execute(c.backgroundJobs, c.commandHistory)

				c.backgroundJobs.ListFinishedJobs(c.stdout)

				if err := c.MakeRawMode(); err != nil {
					return err
				}

				c.command = builtin.NewCommand(c.stdin, c.stdout, c.stderr, new(sync.WaitGroup))

				continue OuterLoop
			case '\x1b':
				nextChar, _, _ := reader.ReadRune()

				if nextChar == '[' {
					nextChar, _, _ = reader.ReadRune()

					switch nextChar {
					case 'A': // Up Arrow
						c.commandHistory.SetBuffer(string(c.command.Cmd))
						c.command.ResetCommand()
						c.command.Cmd = []rune(c.commandHistory.Prev())

						fmt.Fprintf(c.stdout, "\r\x1b[K")
						fmt.Fprint(c.stdout, string(c.prompt))
						fmt.Fprint(c.stdout, string(c.command.Cmd))
					case 'B':
						c.command.ResetCommand()
						c.command.Cmd = []rune(c.commandHistory.Next())

						fmt.Fprintf(c.stdout, "\r\x1b[K")
						fmt.Fprint(c.stdout, string(c.prompt))
						fmt.Fprint(c.stdout, string(c.command.Cmd))
					case 'C':
					case 'D':
					}
				}

			default:
				fmt.Fprint(c.stdout, string(char))
				c.command.Cmd = append(c.command.Cmd, char)
			}
		}
	}
}
