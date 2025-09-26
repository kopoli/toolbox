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
	prog := opts.Get("program-name", "tp")
	helpstr := fmt.Sprintf(`Timestamp stdin or command

Examples:
  Timestamp stdin:
    echo hello | %s

  Timestamp a command:
    %s echo hello

  Timestamp stdin AND a command
    echo hello | %s -force-stdin echo world

  Timestamp stdin interactively AND a command
    %s -force-stdin echo world`, prog, prog, prog, prog)

	base := appkit.NewCommand(nil, "", helpstr)

	base.Flags.SetOutput(stderr)
	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optNoStamp := base.Flags.Bool("no-stamp", false, "No timestamp")
	base.Flags.BoolVar(optNoStamp, "t", false, "No timestamp")

	optStamp := base.Flags.String("stamp", "datetimemilli", "Timestamp formats: datetime, datetimemilli, \"custom:\"")

	optStdinNoPipeWithCmd := base.Flags.Bool("force-stdin", false,
		"Read from stdin when a command is provided")
	base.Flags.BoolVar(optStdinNoPipeWithCmd, "w", false,
		"Read from stdin when a command is provided")

	err := base.Parse(args, opts)
	if err == flag.ErrHelp {
		opts.Set("help-printed", "t")
		return nil
	} else if err != nil {
		return err
	}

	showHelp := func(format string, a ...any) {
		fmt.Fprintf(stdout, "Error: "+format+"\n", a...)
		base.Flags.Usage()
		opts.Set("help-printed", "t")
	}

	if *optVersion {
		fmt.Fprintln(stdout, appkit.VersionString(opts))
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
	default:
		if strings.HasPrefix(*optStamp, "custom:") {
			opts.Set("timestamp-format", strings.TrimPrefix(*optStamp, "custom:"))
		} else {
			showHelp("invalid timestamp-format: %s", *optStamp)
		}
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

func timeStamp(opts appkit.Options) string {
	if opts.IsSet("no-timestamp") {
		return ""
	}

	timeStampFormat := opts.Get("timestamp-format", "")

	return timeStampFormat + ": "
}

func RunCommand(stdout, stderr io.Writer, opts appkit.Options) error {
	args := appkit.SplitArguments(opts.Get("cmdline-args", ""))
	pwo := NewPrefixedWriter("", stdout)
	pwo.Eol = []byte("\n")
	pwo.TimeStamp = timeStamp(opts)
	pwe := NewPrefixedWriter(ansi.ColorCode("red"), stderr)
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

func Main(args []string, opts appkit.Options) error {
	err := Cli(args[1:], opts)
	if err != nil {
		return err
	}

	if opts.IsSet("help-printed") {
		return nil
	}

	cmdArgs := appkit.SplitArguments(opts.Get("cmdline-args", ""))

	stdoutWriter := NewPrefixedWriter("", stdout)
	stdoutWriter.TimeStamp = timeStamp(opts)
	stdoutWriter.Eol = []byte("\n")

	stderrWriter := NewPrefixedWriter(ansi.ColorCode("red"), stderr)
	stderrWriter.TimeStamp = timeStamp(opts)

	readStdin := true

	stdinFile, isStdinFile := stdin.(*os.File)

	if isStdinFile || !(isStdinFile && isPipe(stdinFile)) {
		readStdin = len(cmdArgs) == 0 || opts.IsSet("stdin-with-command")
		stdoutWriter.Eol = []byte("\n")
	} else if len(cmdArgs) > 0 {
		stdoutWriter.Prefix = []byte(ansi.ColorCode("black+h"))
	}

	wg := sync.WaitGroup{}

	var stdinErr error
	var cmdErr error

	if readStdin {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, stdinErr = io.Copy(stdoutWriter, stdin)
		}()
	}

	if len(cmdArgs) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmdErr = RunCommand(stdout, stderr, opts)
		}()
	}

	wg.Wait()

	if stdinErr != nil {
		return fmt.Errorf("could not copy from stdin: %v", stdinErr)
	}
	if cmdErr != nil {
		return fmt.Errorf("could not run command: %v", cmdErr)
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

	fault := func(err error, message string, arg ...string) {
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %s%s: %s\n",
				message, strings.Join(arg, " "), err)
			os.Exit(1)
		}
	}

	err := Main(os.Args, opts)
	fault(err, "")

	os.Exit(0)
}
