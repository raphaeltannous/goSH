package builtin

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

type CommandHistory struct {
	historyFile         string
	historyFilePosition int

	history []string
	buffer  string

	position int

	appendPosition int
}

func NewCommandHistory(historyFile string) (*CommandHistory, error) {
	commandHistory := &CommandHistory{
		historyFile: historyFile,

		history:  make([]string, 0),
		position: 0,
	}

	if historyFile != "" {
		if err := commandHistory.LoadHistory(historyFile); err != nil {
			return nil, err
		}
		commandHistory.historyFilePosition = commandHistory.Len()
	}

	return commandHistory, nil
}

func (c *CommandHistory) AllHistory() []string {
	historyCopy := make([]string, c.Len())
	copy(historyCopy, c.history)
	return historyCopy
}

func (c *CommandHistory) Len() int {
	return len(c.history)
}

func (c *CommandHistory) Add(command []rune) {
	c.history = append(c.history, string(command))
	c.position = len(c.history)
}

func (c *CommandHistory) SetBuffer(buffer string) {
	if c.position == len(c.history) {
		c.buffer = buffer
	}
}

func (c *CommandHistory) Prev() string {
	if len(c.history) == 0 {
		return c.buffer
	}

	if c.position > 0 {
		c.position--
	}

	return c.history[c.position]
}

func (c *CommandHistory) Next() string {
	if len(c.history) == 0 {
		return c.buffer
	}

	if c.position == len(c.history) {
		return c.buffer
	}

	c.position++

	if c.position == len(c.history) {
		return c.buffer
	}

	return c.history[c.position]
}

func (h *CommandHistory) LoadHistory(file string) error {
	historyFile, err := os.Open(file)
	if err != nil {
		return err
	}
	defer historyFile.Close()

	scanner := bufio.NewScanner(historyFile)
	for scanner.Scan() {
		historyLine := scanner.Text()
		h.Add([]rune(historyLine))
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func (h *CommandHistory) WriteHistory(file string) error {
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC

	historyFile, err := os.OpenFile(file, flag, 0644)
	if err != nil {
		return err
	}
	defer historyFile.Close()

	for _, historyLine := range h.AllHistory() {
		historyFile.WriteString(historyLine + "\n")
	}

	return nil
}

func (h *CommandHistory) AppendToHistoryFile() error {
	if h.historyFile != "" {
		var err error
		h.historyFilePosition, err = h.appendHistoryFrom(h.historyFile, h.historyFilePosition)
		return err
	}

	return nil
}

func (h *CommandHistory) AppendHistory(file string) error {
	var err error
	h.appendPosition, err = h.appendHistoryFrom(file, h.appendPosition)
	return err
}

func (h *CommandHistory) appendHistoryFrom(file string, from int) (int, error) {
	flag := os.O_CREATE | os.O_WRONLY | os.O_APPEND

	historyFile, err := os.OpenFile(file, flag, 0644)
	if err != nil {
		return from, nil
	}

	for i := from; i < h.Len(); i++ {
		historyFile.WriteString(h.history[i] + "\n")
	}
	return h.Len(), nil
}

type History struct {
	BuiltinCommand

	*CommandHistory
}

func (h *History) Run() error {
	defer func() {
		if h.IsPiped {
			io.Copy(io.Discard, h.Stdin)
		}
	}()

	switch {
	case len(h.Args) > 1:
		switch h.Args[0] {
		case "-r":
			file := h.Args[1]
			if err := h.CommandHistory.LoadHistory(file); err != nil {
				fmt.Fprintf(h.Stdout, "history: failed to read history from file: %s: %s", file, err.Error())
				return err
			}
		case "-w":
			file := h.Args[1]
			if err := h.CommandHistory.WriteHistory(file); err != nil {
				fmt.Fprintf(h.Stderr, "history: failed to open file for write: %s: %s", file, err.Error())
				return err
			}
		case "-a":
			file := h.Args[1]
			if err := h.CommandHistory.AppendHistory(file); err != nil {
				fmt.Fprintf(h.Stderr, "history: failed to open file for append: %s: %s", file, err.Error())
				return err
			}
		}
	default:
		from := 0
		if len(h.Args) > 0 {
			number, err := strconv.Atoi(h.Args[0])
			if err != nil {
				fmt.Fprintf(h.Stderr, "history: %s: numeric argument required\n", h.Args[0])
				return fmt.Errorf("args[0] is not a number")
			}

			from = max(0, len(h.history)-number)
		}

		for i := from; i < len(h.history); i++ {
			cmd := h.history[i]

			fmt.Fprintf(h.Stdout, "%5d  %s\n", i+1, cmd)
		}
	}

	return nil
}
