package prefixer

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

var prefix = []byte("P: ")

func TestSimple(t *testing.T) {
	cases := []struct {
		name, input, output string
	}{
		{"no newline", "hello", "P: hello"},
		{"trailing newline", "hello\n", "P: hello\n"},
		{
			"multiple newlines",
			`hello
world`,
			`P: hello
P: world`,
		},
		{
			"multiple newlines with trailing newline",
			`hello
world
`,
			`P: hello
P: world
`,
		},
		{"empty write", "", ""},
		{"newline only", "\n", "P: \n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var buf bytes.Buffer
			pw := New(&buf, prefix)
			written, err := pw.Write([]byte(c.input))
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if written != len(c.output) {
				t.Errorf("expected written length %v, got %v", len(c.output), written)
			}
			got := buf.String()
			if got != c.output {
				t.Errorf("got %q, want %q", got, c.output)
			}
		})
	}
}

func TestEmptyPrefix(t *testing.T) {
	cases := []struct {
		name, input string
	}{
		{"no newlines", "hello"},
		{"empty prefix newline", "hello\n"},
		{"empty prefix multiple newlines", "hello\n"},
		{
			"empty prefix multiple newlines",
			`hello
world`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var buf bytes.Buffer
			pw := New(&buf, nil)
			pw.Write([]byte(c.input))
			got := buf.String()
			if got != c.input {
				t.Errorf("got %q, want %q", got, c.input)
			}
		})
	}
}

type errorWriter struct {
	failOn int
}

func (e *errorWriter) Write(p []byte) (int, error) {
	if e.failOn == 0 {
		return 0, errors.New("test writer error")
	}
	e.failOn--
	return io.Discard.Write(p)
}

func TestErrorPrefixWrite(t *testing.T) {
	pw := New(&errorWriter{failOn: 0}, prefix)
	written, err := pw.Write([]byte("hello"))
	if written != 0 {
		t.Errorf("expected 0 bytes written, got %d", written)
	}
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestErrorDataWrite(t *testing.T) {
	pw := New(&errorWriter{failOn: 1}, prefix)
	written, err := pw.Write([]byte("hello\nworld\n"))
	if written != len(prefix) {
		t.Errorf("expected %d bytes written, got %d", len(prefix), written)
	}
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
