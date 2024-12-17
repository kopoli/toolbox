package main

import (
	"io"
	"os"

	"github.com/mgutz/ansi"
)

var (
	stdin  io.Reader      = os.Stdin
	stdout io.WriteCloser = os.Stdout
	stderr io.WriteCloser = os.Stderr

	ColorCode = ansi.ColorCode
)
