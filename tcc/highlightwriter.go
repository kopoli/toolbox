package main

import (
	"bytes"
	"io"
	"regexp"
	"sync"
)

type Color struct {
	Color  string
	Regexp *regexp.Regexp
}

type HighlightWriter struct {
	// Prefix []byte    // Prefix to add to each line
	// Eol    []byte    // Suffix to add each line

	Colors  []Color
	current *Color

	Out io.Writer // Write everything to this writer.
	// TimeStamp string        // Add timestamps to output
	buf *bytes.Buffer // buffer to house incomplete lines

	mutex sync.Mutex
}

// NewPrefixedWriter create a PrefixedWriter with given prefix and write
// everything to out.
func NewHighlightWriter(colors []Color, out io.Writer) *HighlightWriter {
	return &HighlightWriter{
		// Prefix: []byte(prefix),
		// Eol:    []byte("" + ansi.Reset + "\n"),
		Colors: colors,
		Out:    out,
		// TimeStamp: "Jan _2 15:04:05.000: ",
		buf: &bytes.Buffer{},
	}
}

func (h *HighlightWriter) isMatch(buf []byte) *Color {
	for i := range h.Colors {
		if h.Colors[i].Regexp.Match(buf) {
			return &h.Colors[i]
		}
	}
	return nil
}

// Write writes given buf with a possible highlight to the Out writer. Only write lines
// ending with a newline. If the input data doesn't contain a newline, the
// data is written to an internal buffer which is flushed the next time data
// with newline is given.
func (h *HighlightWriter) Write(buf []byte) (n int, err error) {
	// If no bytes to write
	if len(buf) == 0 {
		return 0, nil
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	n = len(buf)

	// stamp := ""
	// if h.TimeStamp != "" {
	// 	stamp = time.Now().Format(h.TimeStamp)
	// }

	// LOGIIKKA
	// - Jos current!=nil, kun tänne tullaan, niin bufferissa jotain
	// - Kun newline -> current = nil
	// - jos current == nil, niin ajetaan matchaus

	// If only one line to write without newline
	lastLineIdx := bytes.LastIndexByte(buf, '\n')
	if lastLineIdx < 0 {
		// If there is nothing in the buffer
		// if h.buf.Len() == 0 {
		// h.buf.WriteString(stamp)
		// h.buf.Write(h.Prefix)
		// }

		// h.current = h.isMatch(buf)
		// if h.current != nil {
		// 	h.buf.WriteString(h.current.Color)
		// }

		// Write only into the buffer
		_, err = h.buf.Write(buf)
		return n, err
	}

	endsInNewline := (buf[len(buf)-1] == '\n')
	lines := bytes.Split(buf, []byte{'\n'})

	// If given data ends in newline, skip the last line
	if endsInNewline {
		lines = lines[:len(lines)-1]
	}

	buf2 := bytes.Buffer{}

	// fmt.Printf("Lines on [%v] endsinnewline %v \n",lines, endsInNewline)
	for i := range lines {
		// If either not first line or first and nothing in buffer
		// if i > 0 || (i == 0 && h.buf.Len() == 0) {
			// h.buf.WriteString(stamp)
			// h.buf.Write(h.Prefix)
		// }

		if i == 0 {
			h.buf.Write(lines[i])
			if h.current == nil {
				h.current = h.isMatch(h.buf.Bytes())
			}
			if h.current != nil {
				buf2.WriteString(h.current.Color)
			}
			h.buf.WriteTo(&buf2)
			if h.current != nil {
				buf2.Write([]byte("" + ColorCode("reset")))
				h.current = nil
			}
			buf2.WriteByte('\n')
			// If either not last line or last line when ends in a newline
		} else if i < len(lines)-1 || (i == len(lines)-1 && endsInNewline) {
			if h.current == nil {
				h.current = h.isMatch(lines[i])
			}
			if h.current != nil {
				buf2.WriteString(h.current.Color)
			}
			buf2.Write(lines[i])
			if h.current != nil {
				buf2.Write([]byte("" + ColorCode("reset")))
				h.current = nil
			}
			buf2.WriteByte('\n')
		}
	}

	// Write to output
	_, err = buf2.WriteTo(h.Out)
	if err != nil {
		return 0, err
	}

	// Write the last line to buffer for next time if newline isn't present
	if !endsInNewline {
		_, err = h.buf.Write(lines[len(lines)-1])
		if err != nil {
			return 0, err
		}
	}

	return n, nil
}
