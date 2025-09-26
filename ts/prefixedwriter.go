package main

import (
	"bytes"
	"io"
	"sync"
	"time"

	"github.com/mgutz/ansi"
)

// Copied from pawnd v0.13.0

// PrefixedWriter is an io.Writer that prefixes and suffixes all lines given
// to it.
type PrefixedWriter struct {
	Prefix    []byte        // Prefix to add to each line
	Eol       []byte        // Suffix to add each line
	Out       io.Writer     // Write everything to this writer.
	TimeStamp string        // Add timestamps to output
	buf       *bytes.Buffer // buffer to house incomplete lines

	mutex sync.Mutex
}

// NewPrefixedWriter create a PrefixedWriter with given prefix and write
// everything to out.
func NewPrefixedWriter(prefix string, out io.Writer) *PrefixedWriter {
	return &PrefixedWriter{
		Prefix:    []byte(prefix),
		Eol:       []byte("" + ansi.Reset + "\n"),
		Out:       out,
		TimeStamp: "Jan _2 15:04:05.000: ",
		buf:       &bytes.Buffer{},
	}
}

// Write writes given buf with a prefix to the Out writer. Only write lines
// ending with a newline. If the input data doesn't contain a newline, the
// data is written to an internal buffer which is flushed the next time data
// with newline is given.
func (p *PrefixedWriter) Write(buf []byte) (n int, err error) {
	// If no bytes to write
	if len(buf) == 0 {
		return 0, nil
	}

	p.mutex.Lock()
	defer p.mutex.Unlock()

	n = len(buf)

	stamp := ""
	if p.TimeStamp != "" {
		stamp = time.Now().Format(p.TimeStamp)
	}

	// If only one line to write without newline
	lastLineIdx := bytes.LastIndexByte(buf, '\n')
	if lastLineIdx < 0 {
		// If there is nothing in the buffer
		if p.buf.Len() == 0 {
			p.buf.WriteString(stamp)
			p.buf.Write(p.Prefix)
		}

		// Write only into the buffer
		_, err = p.buf.Write(buf)
		return n, err
	}

	endsInNewline := (buf[len(buf)-1] == '\n')
	lines := bytes.Split(buf, []byte{'\n'})

	// If given data ends in newline, skip the last line
	if endsInNewline {
		lines = lines[:len(lines)-1]
	}

	// fmt.Printf("Lines on [%v] endsinnewline %v \n",lines, endsInNewline)
	for i := range lines {
		// If either not first line or first and nothing in buffer
		if i > 0 || (i == 0 && p.buf.Len() == 0) {
			p.buf.WriteString(stamp)
			p.buf.Write(p.Prefix)
		}

		// If either not last line or last line when ends in a newline
		if i < len(lines)-1 || (i == len(lines)-1 && endsInNewline) {
			p.buf.Write(lines[i])
			p.buf.Write(p.Eol)
		}
	}

	// Write to output
	_, err = p.buf.WriteTo(p.Out)
	if err != nil {
		return 0, err
	}

	// Write the last line to buffer for next time if newline isn't present
	if !endsInNewline {
		_, err = p.buf.Write(lines[len(lines)-1])
		if err != nil {
			return 0, err
		}
	}

	return n, nil
}
