package ui

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestPick(t *testing.T) {
	items := []Item[string]{
		{Label: "main", Search: "main", Value: "main"},
		{Label: "#123", Search: "#123 fix the scheduler", Value: "pr"},
		{Label: "feature/日本", Search: "feature/日本", Value: "feature"},
	}
	extra := func(query string) []Item[string] {
		if query == "" {
			return nil
		}
		return []Item[string]{{Label: "new", Value: "new:" + query}}
	}

	tests := []struct {
		name  string
		query string
		keys  []string // one element per read
		want  string
	}{
		{name: "enter takes the first item", keys: []string{"\r"}, want: "main"},
		{name: "arrow keys", keys: []string{"\x1b[B", "\x1b[B", "\x1b[A", "\r"}, want: "pr"},
		{name: "arrow keys do not leave the list", keys: []string{"\x1b[A", "\x1b[B\x1b[B\x1b[B\x1b[B", "\r"}, want: "feature"},
		{name: "ctrl-n and ctrl-p", keys: []string{"\x0e\x0e\x10\r"}, want: "pr"},
		{name: "words match in any order", keys: []string{"scheduler fix\r"}, want: "pr"},
		{name: "several keys in one read", keys: []string{"https://github.com/o/r/pull/9\r"}, want: "new:https://github.com/o/r/pull/9"},
		{name: "character split across reads", keys: []string{"\xe6\x97", "\xa5", "\r"}, want: "feature"},
		{name: "backspace removes a whole character", keys: []string{"main日\x7f\r"}, want: "main"},
		{name: "ctrl-u clears the query", keys: []string{"nothing\x15\r"}, want: "main"},
		{name: "initial query", query: "foo", keys: []string{"\r"}, want: "new:foo"},
		{name: "unknown escape sequences are ignored", keys: []string{"\x1b[1;5C\x1b[3~\r"}, want: "main"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &picker[string]{query: tt.query, items: items, extra: extra, width: 80, rows: 2}
			p.filter()
			got, err := p.run(&reads{tt.keys}, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPickCancel(t *testing.T) {
	for _, key := range []string{"\x03", "\x1b"} {
		p := &picker[string]{items: []Item[string]{{Value: "x"}}, width: 80, rows: 2}
		p.filter()
		if _, err := p.run(&reads{[]string{key}}, io.Discard); !errors.Is(err, ErrCancelled) {
			t.Errorf("key %q: got error %v, want %v", key, err, ErrCancelled)
		}
	}
}

// A closed terminal must end the picker rather than make it spin.
func TestPickEOF(t *testing.T) {
	p := &picker[string]{width: 80, rows: 2}
	if _, err := p.run(strings.NewReader(""), io.Discard); err == nil {
		t.Error("expected an error at end of input")
	}
}

type reads struct{ chunks []string }

func (r *reads) Read(b []byte) (int, error) {
	if len(r.chunks) == 0 {
		return 0, io.EOF
	}
	n := copy(b, r.chunks[0])
	r.chunks = r.chunks[1:]
	return n, nil
}
