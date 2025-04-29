package main

import (
	"io"
	"os"
	"sort"
	"strconv"

	"github.com/mgutz/ansi"
)

var (
	stdin  io.Reader      = os.Stdin
	stdout io.WriteCloser = os.Stdout
	stderr io.WriteCloser = os.Stderr

	ColorCode = ansi.ColorCode
)

func GetColors() []string {
	ret := []string{}

	for k := range ansi.Colors {
		// Take only named colors
		_, err :=strconv.Atoi(k)
		if err != nil {
			ret = append(ret, k)
		}
	}

	sort.Strings(ret)
	return ret
}
