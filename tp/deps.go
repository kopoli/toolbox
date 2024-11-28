package main

import (
	"io"
	"os"
)

var (
	stdin  io.Reader      = os.Stdin
	stdout io.WriteCloser = os.Stdout
	stderr io.WriteCloser = os.Stderr
)
