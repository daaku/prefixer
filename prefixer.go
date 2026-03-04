// Package prefixer provides a non-buffering io.Writer that prefixes newlines
// with a given byte sequence.
package prefixer

import (
	"bytes"
	"io"
)

// Writer is a non-buffering io.Writer that writes a prefix after every
// newline as bytes pass through. The prefix is also written before the very
// first byte so that every line including the first is prefixed.
type Writer struct {
	io.Writer
	prefix     []byte
	needPrefix bool // true when the next byte written should be preceded by a prefix
}

// Write implements io.Writer.
// It is non-buffering, every call forwards bytes to the underlying writer
// immediately, inserting the prefix wherever required.
func (pw *Writer) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		if pw.needPrefix {
			nn, err := pw.Writer.Write(pw.prefix)
			written += nn
			if err != nil {
				return written, err
			}
			pw.needPrefix = false
		}

		i := bytes.IndexByte(p, '\n')
		if i == -1 {
			// no newline, just write the rest
			nn, err := pw.Writer.Write(p)
			written += nn
			return written, err
		}

		// write up to and including the newline
		nn, err := pw.Writer.Write(p[:i+1])
		written += nn
		if err != nil {
			return written, err
		}

		p = p[i+1:]
		pw.needPrefix = true // next chunk starts a new line
	}
	return written, nil
}

// New returns a Writer that decorates w.
// prefix is emitted before the first write and after every '\n'.
func New(w io.Writer, prefix []byte) *Writer {
	return &Writer{
		Writer:     w,
		prefix:     prefix,
		needPrefix: true, // emit prefix before the very first line
	}
}
