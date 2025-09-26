package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"unicode"

	"github.com/kopoli/appkit"
)

var (
	version     = "Undefined"
	timestamp   = "Undefined"
	buildGOOS   = "Undefined"
	buildGOARCH = "Undefined"
	progVersion = "" + version

	ErrAnyFailed = fmt.Errorf("failed write(s)")
)

// - Send input parallel to all
// - If one fails, others continue, but the program fails ultimately.
// - If all fail, program fails
// - Program syntax: :/usr/bin/cat arg [...]

func Cli(args []string, opts appkit.Options) error {
	prog := opts.Get("program-name", "tp")
	helpstr := fmt.Sprintf(`Read stdin and write to stdout, files, commands

Examples:
  Write to a file:
    echo hello | %s helloworld.txt

  Write to file AND stdout:
    echo hello | %s helloworld.txt -

  Write to file, stdout AND a program
    echo hello | %s helloworld.txt - ":tr l m"`, prog, prog, prog)

	base := appkit.NewCommand(nil, "", helpstr)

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

	return nil
}

func CreateFileWriter(name string, doAppend bool) (io.WriteCloser, error) {
	mode := os.O_CREATE | os.O_WRONLY
	if doAppend {
		mode |= os.O_APPEND
	} else {
		mode |= os.O_TRUNC
	}
	f, err := os.OpenFile(name, mode, 0644)
	if err != nil {
		return nil, err
	}
	return f, nil
}

type CommandWriter struct {
	cmd    *exec.Cmd
	w      io.WriteCloser
	cancel func()
	wg     sync.WaitGroup
}

func (c *CommandWriter) Write(p []byte) (int, error) {
	return c.w.Write(p)
}

func (c *CommandWriter) Close() error {
	c.w.Close()
	c.wg.Wait()

	if c.cmd.ProcessState.ExitCode() != 0 {
		return fmt.Errorf("exit status %d", c.cmd.ProcessState.ExitCode())
	}
	return nil
}

func CreateCommandWriter(ctx context.Context, args []string) (*CommandWriter, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("invalid command")
	}

	ctx, cancel := context.WithCancel(ctx)

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	w, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}

	err = cmd.Start()
	if err != nil {
		cancel()
		return nil, err
	}
	ret := &CommandWriter{
		cmd,
		w,
		cancel,
		sync.WaitGroup{},
	}

	ret.wg.Add(1)
	go func() {
		_ = cmd.Wait()
		cancel()
		ret.wg.Done()
	}()
	return ret, nil
}

func splitWsQuote(s string) []string {
	quote := rune(0)

	return strings.FieldsFunc(s, func(r rune) bool {
		switch {
		case r == quote:
			quote = rune(0)
			return true
		case quote != rune(0):
			return false
		case unicode.In(r, unicode.Quotation_Mark):
			quote = r
			return true
		default:
			return unicode.IsSpace(r)
		}
	})
}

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
		w      io.WriteCloser
		failed bool
		arg    string
	}

	outputs := []out{}
	cmdPrefix := opts.Get("command-prefix", ":")
	doAppend := opts.IsSet("append")

	ctx := context.Background()

	for i := range args {
		failed := false
		var wc io.WriteCloser
		if strings.HasPrefix(args[i], cmdPrefix) {
			cmd := strings.TrimPrefix(args[i], cmdPrefix)
			wc, err = CreateCommandWriter(ctx, splitWsQuote(cmd))
		} else {
			wc, err = CreateFileWriter(args[i], doAppend)
		}
		if err != nil {
			failed = true
			fmt.Fprintf(stderr, "%s: %v\n", args[i], err)
			continue
		}

		outputs = append(outputs, out{wc, failed, args[i]})
	}

	if !opts.IsSet("quiet") {
		outputs = append(outputs, out{stdout, false, "stdout"})
	}

	buf := make([]byte, 1024)
	anyFailed := false
	for {
		var nr, nw int
		nr, err = stdin.Read(buf)
		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(stderr, "stdin: %v\n", err)
			}
			break
		}
		if nr <= 0 {
			break
		}
		succeeded := false
		for i := range outputs {
			if !outputs[i].failed {
				nw, err = outputs[i].w.Write(buf[0:nr])
				fmt.Println("Writing to", outputs[i].arg, "nr", nr, "nw", nw, err)
				if nr != nw && err == nil {
					err = io.ErrShortWrite
				}
				if err != nil {
					fmt.Fprintf(stderr, "%s: %v\n", outputs[i].arg, err)
					outputs[i].failed = true
					anyFailed = true
				} else {
					succeeded = true
				}
			}
		}
		if !succeeded {
			break
		}
	}

	for i := range outputs {
		err = outputs[i].w.Close()
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", outputs[i].arg, err)
			anyFailed = true
		}
	}

	if anyFailed {
		return ErrAnyFailed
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

	// fault := func(err error, message string, arg ...string) {
	// 	if err != nil {
	// 		_, _ = fmt.Fprintf(os.Stderr, "Error: %s%s: %s\n",
	// 			message, strings.Join(arg, " "), err)
	// 		os.Exit(1)
	// 	}
	// }

	err := Main(os.Args, opts)
	if err != nil {
		os.Exit(1)
	}

	os.Exit(0)
}
