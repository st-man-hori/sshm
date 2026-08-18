// Package ui provides small interactive terminal helpers: a filterable
// list selector, a default-prefilled text prompt, and a yes/no confirm.
package ui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// ErrCancelled is returned by Select when the user aborts (Esc / Ctrl-C).
var ErrCancelled = errors.New("cancelled")

// Item is one row offered to Select.
type Item struct {
	Label string // primary text, e.g. the host alias
	Sub   string // secondary text, e.g. description or HostName
}

const maxVisibleRows = 10

// Select shows an interactive, type-to-filter list and returns the index
// of the chosen item within items (not within the filtered view).
func Select(items []Item, prompt string) (int, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return -1, errors.New("this command requires an interactive terminal")
	}

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return -1, err
	}
	defer term.Restore(fd, oldState)

	reader := bufio.NewReader(os.Stdin)
	var query string
	cursor := 0
	linesDrawn := 0

	filtered := func() []int {
		q := strings.ToLower(query)
		var idxs []int
		for i, it := range items {
			if q == "" || strings.Contains(strings.ToLower(it.Label+" "+it.Sub), q) {
				idxs = append(idxs, i)
			}
		}
		return idxs
	}

	redraw := func(idxs []int) {
		if linesDrawn > 0 {
			fmt.Printf("\x1b[%dA", linesDrawn) // move cursor up to start of our block
		}
		fmt.Print("\r\x1b[J") // clear from cursor to end of screen

		fmt.Printf("%s\r\n> %s█\r\n", prompt, query)
		lines := 2
		if len(idxs) == 0 {
			fmt.Print("  (no matches)\r\n")
			lines++
		}
		for i, idx := range idxs {
			if i >= maxVisibleRows {
				fmt.Printf("  … %d more\r\n", len(idxs)-maxVisibleRows)
				lines++
				break
			}
			it := items[idx]
			line := it.Label
			if it.Sub != "" {
				line += "  — " + it.Sub
			}
			if i == cursor {
				fmt.Printf("\x1b[7m  %s\x1b[0m\r\n", line)
			} else {
				fmt.Printf("  %s\r\n", line)
			}
			lines++
		}
		linesDrawn = lines
	}

	idxs := filtered()
	redraw(idxs)

	restore := func() {
		if linesDrawn > 0 {
			fmt.Printf("\x1b[%dA\r\x1b[J", linesDrawn)
		}
	}

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			restore()
			return -1, err
		}

		switch r {
		case 0x03: // Ctrl-C
			restore()
			return -1, ErrCancelled
		case 0x1b: // Esc, or the start of an arrow-key escape sequence
			if reader.Buffered() == 0 {
				restore()
				return -1, ErrCancelled
			}
			b1, _ := reader.ReadByte()
			if b1 == '[' {
				b2, _ := reader.ReadByte()
				switch b2 {
				case 'A': // up
					if cursor > 0 {
						cursor--
					}
				case 'B': // down
					if cursor < len(idxs)-1 && cursor < maxVisibleRows-1 {
						cursor++
					}
				}
			}
		case 0x0e: // Ctrl-N
			if cursor < len(idxs)-1 && cursor < maxVisibleRows-1 {
				cursor++
			}
		case 0x10: // Ctrl-P
			if cursor > 0 {
				cursor--
			}
		case '\r', '\n':
			if len(idxs) == 0 || cursor >= len(idxs) {
				continue
			}
			restore()
			return idxs[cursor], nil
		case 0x7f, 0x08: // Backspace
			if len(query) > 0 {
				runes := []rune(query)
				query = string(runes[:len(runes)-1])
				cursor = 0
			}
		case 0x15: // Ctrl-U: clear query
			query = ""
			cursor = 0
		default:
			if r >= 0x20 {
				query += string(r)
				cursor = 0
			}
		}

		idxs = filtered()
		if cursor >= len(idxs) {
			cursor = 0
			if cursor < 0 {
				cursor = 0
			}
		}
		redraw(idxs)
	}
}
