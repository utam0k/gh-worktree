// Package ui implements the interactive list used to choose PRs and worktrees.
package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/term"
)

// Item is one line of the list. Search is what the query is matched against.
type Item[T any] struct {
	Label  string
	Search string
	Value  T
}

// ErrCancelled is returned when the user leaves the list without choosing.
var ErrCancelled = errors.New("cancelled")

// Pick shows items and returns the value of the chosen one. query is the
// initial search text. If extra is not nil, the items it returns for the
// current query are listed below the matches.
func Pick[T any](title string, query string, items []Item[T], extra func(query string) []Item[T]) (T, error) {
	var zero T
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return zero, err
	}
	defer term.Restore(fd, oldState)

	width, height, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || width < 20 || height < 10 {
		width, height = 80, 24
	}

	// Draw on stderr so that only the result reaches stdout, e.g. when run as
	// `cd "$(gh worktree cd)"`. The alternate screen keeps the scrollback intact.
	fmt.Fprint(os.Stderr, "\033[?1049h\033[?25l")
	defer fmt.Fprint(os.Stderr, "\033[?25h\033[?1049l")

	p := &picker[T]{title: title, query: query, items: items, extra: extra, width: width, rows: height - 6}
	p.filter()
	return p.run(os.Stdin, os.Stderr)
}

type picker[T any] struct {
	title string
	query string
	items []Item[T]
	extra func(query string) []Item[T]
	width int
	rows  int

	shown    []Item[T]
	selected int
	top      int
}

func (p *picker[T]) run(in io.Reader, out io.Writer) (T, error) {
	var zero T
	var pending []byte
	buf := make([]byte, 1024)
	for {
		p.render(out)

		n, err := in.Read(buf)
		if n == 0 && err != nil {
			return zero, fmt.Errorf("failed to read input: %w", err)
		}
		pending = append(pending, buf[:n]...)

		// One read can hold several keys, e.g. when a URL is pasted.
		for len(pending) > 0 {
			key, size := nextKey(pending)
			if size == 0 {
				break // incomplete character; wait for the rest
			}
			pending = pending[size:]

			switch key {
			case keyEnter:
				if len(p.shown) > 0 {
					return p.shown[p.selected].Value, nil
				}
			case keyCancel:
				return zero, ErrCancelled
			case keyUp:
				p.move(-1)
			case keyDown:
				p.move(1)
			case keyBackspace:
				if runes := []rune(p.query); len(runes) > 0 {
					p.query = string(runes[:len(runes)-1])
					p.filter()
				}
			case keyClear:
				p.query = ""
				p.filter()
			default:
				if unicode.IsPrint(key) {
					p.query += string(key)
					p.filter()
				}
			}
		}
	}
}

// Keys other than printable characters. Negative so they cannot clash with one.
const (
	keyIgnored rune = -(iota + 1)
	keyEnter
	keyCancel
	keyUp
	keyDown
	keyBackspace
	keyClear
)

// nextKey decodes the first key in b and returns how many bytes it used, or 0
// if b ends in the middle of a character.
func nextKey(b []byte) (rune, int) {
	switch b[0] {
	case '\r', '\n':
		return keyEnter, 1
	case 3: // Ctrl-C
		return keyCancel, 1
	case 16: // Ctrl-P
		return keyUp, 1
	case 14: // Ctrl-N
		return keyDown, 1
	case 8, 127:
		return keyBackspace, 1
	case 21: // Ctrl-U
		return keyClear, 1
	case 27:
		return escapeKey(b)
	}
	if !utf8.FullRune(b) {
		return keyIgnored, 0
	}
	return utf8.DecodeRune(b)
}

func escapeKey(b []byte) (rune, int) {
	if len(b) == 1 {
		return keyCancel, 1 // the Esc key itself
	}
	if b[1] != '[' && b[1] != 'O' {
		return keyIgnored, 2
	}
	for i := 2; i < len(b); i++ {
		if b[i] < 0x40 || b[i] > 0x7e {
			continue // parameter of the sequence
		}
		switch b[i] {
		case 'A':
			return keyUp, i + 1
		case 'B':
			return keyDown, i + 1
		}
		return keyIgnored, i + 1
	}
	return keyIgnored, len(b)
}

// filter shows the items that contain every word of the query.
func (p *picker[T]) filter() {
	words := strings.Fields(strings.ToLower(p.query))
	p.shown = nil
	for _, item := range p.items {
		search := strings.ToLower(item.Search)
		matches := true
		for _, word := range words {
			matches = matches && strings.Contains(search, word)
		}
		if matches {
			p.shown = append(p.shown, item)
		}
	}
	if p.extra != nil {
		p.shown = append(p.shown, p.extra(strings.TrimSpace(p.query))...)
	}
	p.selected, p.top = 0, 0
}

func (p *picker[T]) move(delta int) {
	next := p.selected + delta
	if next < 0 || next >= len(p.shown) {
		return
	}
	p.selected = next
	if next < p.top {
		p.top = next
	} else if next >= p.top+p.rows {
		p.top = next - p.rows + 1
	}
}

func (p *picker[T]) render(out io.Writer) {
	var b strings.Builder
	b.WriteString("\033[2J\033[H")
	fmt.Fprintf(&b, "\033[1m%s\033[0m\n", p.title)
	fmt.Fprintf(&b, "\033[90m%s\033[0m\n\n", truncate("type to search, ↑↓ to move, Enter to choose, Esc to cancel", p.width))
	fmt.Fprintf(&b, "\033[1m>\033[0m %s_\n\n", p.query)

	if len(p.shown) == 0 {
		b.WriteString("\033[90m  no match\033[0m\n")
	}
	end := min(p.top+p.rows, len(p.shown))
	for i := p.top; i < end; i++ {
		label := truncate(" "+p.shown[i].Label+" ", p.width)
		if i == p.selected {
			label = "\033[7m" + label + "\033[0m"
		}
		b.WriteString(label)
		if i < end-1 {
			b.WriteString("\n")
		}
	}
	if end < len(p.shown) {
		fmt.Fprintf(&b, "\n\033[90m  %d more\033[0m", len(p.shown)-end)
	}

	// Raw mode turns off output processing, so each newline needs a carriage return.
	fmt.Fprint(out, strings.ReplaceAll(b.String(), "\n", "\r\n"))
}

// truncate cuts s to width terminal columns.
func truncate(s string, width int) string {
	columns := 0
	for i, r := range s {
		columns++
		if r >= 0x1100 {
			columns++ // East Asian characters and emoji take two columns
		}
		if columns >= width {
			return s[:i] + "…"
		}
	}
	return s
}
