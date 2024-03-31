package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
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

func Cli(args []string, opts appkit.Options) error {
	base := appkit.NewCommand(nil, "", "Timestamp stdin or command")

	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optNoStamp := base.Flags.Bool("no-stamp", false, "No timestamp")
	base.Flags.BoolVar(optNoStamp, "t", false, "No timestamp")

	optTSPipeWithCmd := base.Flags.Bool("prefix-pipe-command", false, "Prefix piped stdin when also running a command")
	base.Flags.BoolVar(optTSPipeWithCmd, "p", false, "Prefix piped stdin when also running a command")

	optStdinNoPipeWithCmd := base.Flags.Bool("stdin-without-pipe-and-command", false, "Read from stdin when it is not a pipe and a command is provided")
	base.Flags.BoolVar(optStdinNoPipeWithCmd, "w", false, "Read from stdin when it is not a pipe and a command is provided")

	err := base.Parse(args, opts)
	if err == flag.ErrHelp {
		opts.Set("help-printed", "t")
		return nil
	} else if err != nil {
		return err
	}

	if *optVersion {
		fmt.Fprintln(os.Stdout, appkit.VersionString(opts))
		return nil
	}
	if *optVerbose {
		opts.Set("flag-verbose", "t")
	}

	if *optNoStamp {
		opts.Set("no-timestamp", "t")
	}

	if *optTSPipeWithCmd {
		opts.Set("timestamp-piped-stdin", "t")
	}

	if *optStdinNoPipeWithCmd {
		opts.Set("stdin-with-command", "t")
	}

	return nil
}

func isPipe(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}

	return fi.Mode()&os.ModeNamedPipe != 0
}

func RunCommand(opts appkit.Options) (err error) {
	args := appkit.SplitArguments(opts.Get("cmdline-args", ""))
	timeStampFormat := opts.Get("timestamp-format", "")
	pwo := NewPrefixedWriter("", os.Stdout)
	pwo.TimeStamp = timeStampFormat + ": "
	pwe := NewPrefixedWriter(ansi.ColorCode("red"), os.Stderr)
	pwe.TimeStamp = timeStampFormat + ": "
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = pwo
	cmd.Stderr = pwe

	err = cmd.Run()
	if err != nil {
		fmt.Fprintf(pwe, "Command failed: %s\n", err)
		return
	}

	return
}

func main() {
	opts := appkit.NewOptions()

	opts.Set("program-name", os.Args[0])
	opts.Set("program-version", progVersion)
	opts.Set("program-timestamp", timestamp)
	opts.Set("program-buildgoos", buildGOOS)
	opts.Set("program-buildgoarch", buildGOARCH)
	opts.Set("timestamp-format", time.DateTime)

	err := Cli(os.Args[1:], opts)
	fault(err, "Parsing command line failed")

	if opts.IsSet("help-printed") {
		os.Exit(0)
	}

	cmdArgs := appkit.SplitArguments(opts.Get("cmdline-args", ""))

	timeStampFormat := opts.Get("timestamp-format", "")
	stdinWriter := NewPrefixedWriter("", os.Stdout)
	stdinWriter.TimeStamp = timeStampFormat + ": "

	readStdin := true

	if !isPipe(os.Stdin) {
		readStdin = len(cmdArgs) == 0 || opts.IsSet("stdin-with-command")
	} else {
		fmt.Println("STDIN IS PIPE")
		if len(cmdArgs) > 0 && !opts.IsSet("prefix-piped-stdin") {
			stdinWriter.TimeStamp = ""
		}
		stdinWriter.Prefix = []byte(ansi.ColorCode("black+h"))
	}

	wg := sync.WaitGroup{}

	var stdinErr error
	var cmdErr error

	if readStdin {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, stdinErr = io.Copy(stdinWriter, os.Stdin)
			fmt.Println("STDIN COPY COMPLETE")
		}()
	}

	if len(cmdArgs) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmdErr = RunCommand(opts)
			fmt.Println("COMMAND COMPLETE")
		}()
	}

	wg.Wait()

	fault(stdinErr, "Could not copy from stdin")
	fault(cmdErr, "Could not run command")

	os.Exit(0)

	// wr := NewPrefixedWriter(ansi.ColorCode("yellow"), os.Stdout)

	// wr.TimeStamp = time.DateTime + ": "

	// fmt.Fprintln(wr, strings.Join(os.Args[1:], " "))

	// _, err = io.Copy(wr, os.Stdin)
	// fault(err, "Could not copy from stdin")
}
