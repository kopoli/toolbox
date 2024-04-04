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

func Cli(args []string, opts appkit.Options) error {
	base := appkit.NewCommand(nil, "", "Timestamp stdin or command")

	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optNoStamp := base.Flags.Bool("no-stamp", false, "No timestamp")
	base.Flags.BoolVar(optNoStamp, "t", false, "No timestamp")

	optStamp := base.Flags.String("stamp", "datetimemilli", "Timestamp formats: datetime, datetimemilli")

	// optMilli := base.Flags.Bool("milliseconds", false, "Set timestamp formats datetimemilli")
	// base.Flags.BoolVar(optMilli, "m", false, "Set timestamp formats datetimemilli")

	optStdinNoPipeWithCmd := base.Flags.Bool("stdin-without-pipe-and-command", false,
		"Read from stdin when it is not a pipe and a command is provided")
	base.Flags.BoolVar(optStdinNoPipeWithCmd, "w", false,
		"Read from stdin when it is not a pipe and a command is provided")

	err := base.Parse(args, opts)
	if err == flag.ErrHelp {
		opts.Set("help-printed", "t")
		return nil
	} else if err != nil {
		return err
	}

	if *optVersion {
		fmt.Fprintln(os.Stdout, appkit.VersionString(opts))
		opts.Set("help-printed", "t")
		return nil
	}
	if *optVerbose {
		opts.Set("flag-verbose", "t")
	}

	if *optNoStamp {
		opts.Set("no-timestamp", "t")
	}

	if *optStdinNoPipeWithCmd {
		opts.Set("stdin-with-command", "t")
	}

	switch *optStamp {
	case "datetime":
		opts.Set("timestamp-format", time.DateTime)
	case "datetimemilli":
		opts.Set("timestamp-format", time.DateTime+".000")
	}

	// if *optMilli {
	// 	opts.Set("timestamp-format", time.DateTime+".000")
	// }

	return nil
}

func isPipe(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}

	return fi.Mode()&os.ModeNamedPipe != 0
}

func timeStamp(opts appkit.Options) string {
	if opts.IsSet("no-timestamp") {
		return ""
	}

	timeStampFormat := opts.Get("timestamp-format", "")

	return timeStampFormat + ": "
}

func RunCommand(opts appkit.Options) (error) {
	args := appkit.SplitArguments(opts.Get("cmdline-args", ""))
	pwo := NewPrefixedWriter("", os.Stdout)
	pwo.Eol = []byte("\n")
	pwo.TimeStamp = timeStamp(opts)
	pwe := NewPrefixedWriter(ansi.ColorCode("red"), os.Stderr)
	pwe.TimeStamp = timeStamp(opts)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = pwo
	cmd.Stderr = pwe

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("%s: %v", strings.Join(args, " "), err)
	}

	return nil
}

func main() {
	opts := appkit.NewOptions()

	opts.Set("program-name", os.Args[0])
	opts.Set("program-version", progVersion)
	opts.Set("program-timestamp", timestamp)
	opts.Set("program-buildgoos", buildGOOS)
	opts.Set("program-buildgoarch", buildGOARCH)
	opts.Set("timestamp-format", time.DateTime)

	stderrWriter := NewPrefixedWriter(ansi.ColorCode("red"), os.Stderr)

	fault := func(err error, message string, arg ...string) {
		if err != nil {
			_, _ = fmt.Fprintf(stderrWriter, "Error: %s%s: %s\n",
				message, strings.Join(arg, " "), err)
			os.Exit(1)
		}
	}

	err := Cli(os.Args[1:], opts)
	fault(err, "Parsing command line failed")

	if opts.IsSet("help-printed") {
		os.Exit(0)
	}

	cmdArgs := appkit.SplitArguments(opts.Get("cmdline-args", ""))

	stdinWriter := NewPrefixedWriter("", os.Stdout)
	stdinWriter.TimeStamp = timeStamp(opts)
	stderrWriter.TimeStamp = timeStamp(opts)

	readStdin := true

	if !isPipe(os.Stdin) {
		readStdin = len(cmdArgs) == 0 || opts.IsSet("stdin-with-command")
		stdinWriter.Eol = []byte("\n")
	} else if len(cmdArgs) > 0 {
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
		}()
	}

	if len(cmdArgs) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmdErr = RunCommand(opts)
		}()
	}

	wg.Wait()

	fault(stdinErr, "Could not copy from stdin")
	fault(cmdErr, "Could not run command")

	os.Exit(0)
}
