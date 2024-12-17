package main

import (
	"bytes"
	"regexp"
	"testing"
)

func testColorCode(s string) string {
	return s
}

func Test_HighlightWriter(t *testing.T) {
	oldCC := ColorCode
	ColorCode = testColorCode
	colors := []Color{
		{"ABC", regexp.MustCompile("abc")},
		{"OTHER", regexp.MustCompile("ot")},
	}
	tests := []struct {
		name   string
		input  string
		inbuf  string
		output string
	}{
		{"Empty data", "", "", ""},
		{"Newline only", "\n", "", "\n"},
		{"One line match", "abc\n", "", "ABCabcreset\n"},
		{"One line no-match", "cde\n", "", "cde\n"},
		{"One line no-newline", "abc", "", "abc"},
		{"One line in-buffer", "abc\n", "pre", "ABCpreabcreset\n"},
		{"One line match in-buffer", "def\n", "abc", "ABCabcdefreset\n"},
		{"One line in-buffer no-newline", "abc", "pre", "preabc"},
		{"Two lines", "abc\nf\n", "", "ABCabcreset\nf\n"},
		{"Two lines in-buffer", "abc\nf\n", "pre", "ABCpreabcreset\nf\n"},
		{"Two lines, last without newline", "abc\nf", "", "ABCabcreset\nf"},
		{"Three lines", "abc\nf\not\n", "", "ABCabcreset\nf\nOTHERotreset\n"},
		{"Three lines in-buffer", "abc\nf\ng\n", "pre", "ABCpreabcreset\nf\ng\n"},
		{"Three lines, last without newline", "abc\nf", "", "ABCabcreset\nf"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &bytes.Buffer{}
			p := &HighlightWriter{
				Colors: colors,
				Out: out,
				buf: bytes.NewBufferString(tt.inbuf),
			}
			_, err := p.Write([]byte(tt.input))
			if err != nil {
				t.Errorf("Write() error = %v", err)
				return
			}
			_, err = p.buf.WriteTo(out)
			if err != nil {
				t.Errorf("Emptying internal buffer WriteTo() error = %v", err)
				return
			}
			if out.String() != tt.output {
				t.Errorf("Unexpected output:\ndata:\ngot: [%v]\nexpected: [%v]",
					out.String(), tt.output,
				)
				return
			}
		})
	}
	ColorCode = oldCC
}
