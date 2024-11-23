package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/kopoli/appkit"
)

var (
	version     = "Undefined"
	timestamp   = "Undefined"
	buildGOOS   = "Undefined"
	buildGOARCH = "Undefined"
	progVersion = "" + version
)

// - Send input parallel to all
// - If one fails, others continue, but the program fails ultimately.
// - If all fail, program fails
// - Program syntax: :/usr/bin/cat arg [...]

func Cli(args []string, opts appkit.Options) error {
	base := appkit.NewCommand(nil, "", "Read stdin and write to stdout, files, commands")

	base.Flags.SetOutput(stderr)
	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optPrefix := base.Flags.String("command-prefix", ":", "Prefix for arguments interpret as commands")
	base.Flags.StringVar(optPrefix, "p", ":", "Prefix for arguments interpret as commands")

	optQuiet := base.Flags.Bool("quiet", false, "Prevent printing to stdout")
	base.Flags.BoolVar(optQuiet, "q", false, "Prevent printing to stdout")

	optAppend := base.Flags.Bool("append", false, "Append to files")
	base.Flags.BoolVar(optAppend, "a", false, "Append to files")

	err := base.Parse(args, opts)
	if err == flag.ErrHelp {
		opts.Set("help-printed", "t")
		return nil
	} else if err != nil {
		return err
	}

	// showHelp := func(format string, a ...any) {
	// 	fmt.Fprintf(stdout, "Error: "+format+"\n", a...)
	// 	base.Flags.Usage()
	// 	opts.Set("help-printed", "t")
	// }

	if *optVersion {
		fmt.Fprintln(stdout, appkit.VersionString(opts))
		opts.Set("help-printed", "t")
		return nil
	}
	if *optVerbose {
		opts.Set("flag-verbose", "t")
	}

	opts.Set("command-prefix", *optPrefix)

	if *optQuiet {
		opts.Set("quiet", "t")
	}

	if *optAppend {
		opts.Set("append", "t")
	}

	// args = appkit.SplitArguments(opts.Get("cmdline-args", ""))
	// if len(args) == 0 {
	// 	showHelp("No arguments given")
	// 	return nil
	// }

	return nil
}

func CreateFileWriter(name string, doAppend bool) (io.WriteCloser, error) {
	mode := os.O_CREATE | os.O_WRONLY
	if doAppend {
		mode |= os.O_APPEND
	}
	f, err := os.OpenFile(name, mode, 0644)
	if err != nil {
		return nil, err
	}
	return f, nil
}

type CommandWriter struct {
	cmd    *exec.Cmd
	w      io.Writer
	cancel func()
}

func (c *CommandWriter) Write(p []byte) (int, error) {
	// TODO if already exited
	return c.w.Write(p)
}

func (c *CommandWriter) Close() error {
	// TODO if already exited
	c.cancel()
	return c.cmd.Err
}

func CreateCommandWriter(args []string, ctx context.Context) (*CommandWriter, error) {
	r, w := io.Pipe()
	ctx, cancel := context.WithCancel(ctx)

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = r
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Run()
	if err != nil {
		cancel()
		return nil, err
	}

	return &CommandWriter{
		cmd,
		w,
		cancel,
	}, nil
}

// func RunCommand(stdin io.Reader, args []string) error {
// 	cmd := exec.Command(args[0], args[1:]...)
// 	cmd.Stdin = stdin
// 	cmd.Stdout = stdout
// 	cmd.Stderr = stderr

// 	err := cmd.Run()
// 	if err != nil {
// 		return fmt.Errorf("%s: %v", strings.Join(args, " "), err)
// 	}

// 	// io.TeeReader()
// 	// io.MultiWriter()

// 	return nil
// }

// func PipeAll(stdin io.Reader, ) error {
	
// }

// func parseCommandArgs()

func Main(args []string, opts appkit.Options) error {
	err := Cli(args[1:], opts)
	if err != nil {
		return err
	}

	if opts.IsSet("help-printed") {
		return nil
	}

	args = appkit.SplitArguments(opts.Get("cmdline-args", ""))

	type out struct {
		w io.WriteCloser
		failed bool
	}

	outputs := make([]out, len(args))
	writers := []io.Writer{stdout}
	cmdPrefix := opts.Get("command-prefix", ":")
	doAppend := opts.IsSet("append")

	for i := range args {
		if strings.HasPrefix(args[i], cmdPrefix) {
			// TODO
		} else {
			outputs[i].w, err = CreateFileWriter(args[i], doAppend)
			if err != nil {
				fmt.Fprintf(stderr, "%s: %v", args[i], err)
				outputs[i].failed = true
				continue
			}
		}
		writers = append(writers, outputs[i].w)
	}

	mw := io.MultiWriter(writers...)
	_, err = io.Copy(mw, stdin)
	return err
}

func main() {
	opts := appkit.NewOptions()

	opts.Set("program-name", os.Args[0])
	opts.Set("program-version", progVersion)
	opts.Set("program-timestamp", timestamp)
	opts.Set("program-buildgoos", buildGOOS)
	opts.Set("program-buildgoarch", buildGOARCH)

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
