package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kopoli/appkit"
	"github.com/mgutz/ansi"
)

var (
	version     = "Undefined"
	timestamp   = "Undefined"
	buildGOOS   = "Undefined"
	buildGOARCH = "Undefined"
	progVersion = "" + version
)

// Timestamp output

func fault(err error, message string, arg ...string) {
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %s%s: %s\n",
			message, strings.Join(arg, " "), err)
		os.Exit(1)
	}
}

func Cli() {
	// base := appkit.NewCommand(nil, "", "Run commands in multiple directories")
	
	

}

func main() {

	opts := appkit.NewOptions()

	opts.Set("program-name", os.Args[0])
	opts.Set("program-version", progVersion)
	opts.Set("program-timestamp", timestamp)
	opts.Set("program-buildgoos", buildGOOS)
	opts.Set("program-buildgoarch", buildGOARCH)

	wr := NewPrefixedWriter(ansi.ColorCode("yellow"), os.Stdout)

	wr.TimeStamp = time.DateTime + ": "

	fmt.Fprintln(wr, strings.Join(os.Args[1:], " "))
}
