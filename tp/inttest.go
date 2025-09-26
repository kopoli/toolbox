// +build ignore

package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if os.Args[1] == "fail" {
		os.Exit(1)
	}

	fmt.Println(strings.Join(os.Args[1:], " "))
	_, _ = io.Copy(os.Stdout, os.Stdin)

	
	os.Exit(0)
}
