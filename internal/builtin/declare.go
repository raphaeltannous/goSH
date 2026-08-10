package builtin

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

type Declare BuiltinCommand

var declaredVariables = make(map[string]string)

func (d *Declare) Run() error {
	defer func() {
		if d.IsPiped {
			io.Copy(io.Discard, d.Stdin)
		}
	}()

	if len(d.Args) == 0 {
		return nil
	}

	switch d.Args[0] {
	case "-p":
		for _, variable := range d.Args[1:] {
			if value, ok := declaredVariables[variable]; ok {
				fmt.Fprintf(d.Stdout, "declare -- %s=%q \n", variable, value)
			} else {
				fmt.Fprintf(d.Stderr, "declare: %s: not found\n", variable)
			}
		}
	default:
		declaration := strings.Split(d.Args[0], "=")
		if len(declaration) == 2 {
			if d.isVariableNameValid(declaration[0]) {
				declaredVariables[declaration[0]] = declaration[1]
			} else {
				fmt.Fprintf(d.Stderr, "declare: `%s=%s': not a valid identifier\n", declaration[0], declaration[1])
			}
		} else {
			fmt.Fprintf(d.Stderr, "declare: invalid argument\n")
		}
	}

	return nil
}

func (d *Declare) isVariableNameValid(variableName string) bool {
	if len(variableName) == 0 {
		return false
	}

	firstChar := rune(variableName[0])
	if firstChar != '_' && !unicode.IsLetter(firstChar) {
		return false
	}

	for i := 1; i < len(variableName); i++ {
		char := rune(variableName[i])
		if char != '_' && !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return false
		}
	}

	return true
}
