package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var stdin = bufio.NewReader(os.Stdin)

// Prompt asks for a value with no default. Empty input is returned as "".
func Prompt(label string) (string, error) {
	fmt.Printf("%s: ", label)
	line, err := stdin.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// PromptWithDefault shows current as the default. Pressing Enter with no
// input keeps current; typing "-" clears the field to empty; any other
// input replaces it.
func PromptWithDefault(label, current string) (string, error) {
	if current != "" {
		fmt.Printf("%s [%s]: ", label, current)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, err := stdin.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	switch {
	case line == "":
		return current, nil
	case line == "-":
		return "", nil
	default:
		return line, nil
	}
}

// Chain runs a sequence of prompts, short-circuiting on the first error so
// callers don't need to check err after every question.
type Chain struct {
	Err error
}

func (c *Chain) Ask(label string) string {
	if c.Err != nil {
		return ""
	}
	v, err := Prompt(label)
	if err != nil {
		c.Err = err
	}
	return v
}

func (c *Chain) AskDefault(label, current string) string {
	if c.Err != nil {
		return current
	}
	v, err := PromptWithDefault(label, current)
	if err != nil {
		c.Err = err
	}
	return v
}

// Confirm asks a yes/no question. defaultNo controls what bare Enter means.
func Confirm(label string, defaultNo bool) (bool, error) {
	hint := "y/N"
	if !defaultNo {
		hint = "Y/n"
	}
	fmt.Printf("%s [%s]: ", label, hint)
	line, err := stdin.ReadString('\n')
	if err != nil {
		return false, err
	}
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return !defaultNo, nil
	}
	return line == "y" || line == "yes", nil
}
