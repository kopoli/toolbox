package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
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

func Cli(args []string, opts appkit.Options) error {
	base := appkit.NewCommand(nil, "", "Colorize stdin with regular expressions")

	base.Flags.SetOutput(stderr)
	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optSeparator := base.Flags.String("color-separator", ":", "Separator for color name and regexp")
	base.Flags.StringVar(optSeparator, "c", ":", "Separator for color name and regexp")

	// optQuiet := base.Flags.Bool("quiet", false, "Prevent printing to stdout")
	// base.Flags.BoolVar(optQuiet, "q", false, "Prevent printing to stdout")

	// optAppend := base.Flags.Bool("append", false, "Append to files")
	// base.Flags.BoolVar(optAppend, "a", false, "Append to files")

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

	opts.Set("color-separator", *optSeparator)

	// if *optQuiet {
	// 	opts.Set("quiet", "t")
	// }

	// if *optAppend {
	// 	opts.Set("append", "t")
	// }

	args = appkit.SplitArguments(opts.Get("cmdline-args", ""))
	if len(args) == 0 {
		showHelp("No arguments given")
		return nil
	}

	return nil
}

func parseRegexps(args []string, separator string) ([]Color, error) {
	ret := make([]Color, len(args))
	for i := range args {
		cre := strings.Split(args[i], separator)
		var err error
		if len(cre) != 2 {
			return nil, fmt.Errorf("invalid color-regexp pair: %v", args[i])
		}

		ret[i].Color = ColorCode(cre[0])
		ret[i].Regexp, err = regexp.Compile(cre[1])
		if err != nil {
			return nil, fmt.Errorf("invalid regular expression: %v", cre[1])
		}
	}
	return ret, nil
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

	c, err := parseRegexps(args, opts.Get("color-separator", ":"))
	fmt.Println("Colors", c)

	// type out struct {
	// 	w      io.WriteCloser
	// 	failed bool
	// 	arg    string
	// }

	// outputs := make([]out, len(args)+1)
	// cmdPrefix := opts.Get("command-prefix", ":")
	// doAppend := opts.IsSet("append")

	// ctx := context.Background()

	// for i := range args {
	// 	outputs[i].arg = args[i]
	// 	if strings.HasPrefix(args[i], cmdPrefix) {
	// 		cmd := strings.TrimPrefix(args[i], cmdPrefix)
	// 		outputs[i].w, err = CreateCommandWriter(ctx, splitWsQuote(cmd))
	// 	} else {
	// 		outputs[i].w, err = CreateFileWriter(args[i], doAppend)
	// 	}
	// 	if err != nil {
	// 		fmt.Fprintf(stderr, "%s: %v", args[i], err)
	// 		outputs[i].failed = true
	// 		continue
	// 	}
	// }

	// outputs[len(args)] = out{
	// 	stdout,
	// 	false,
	// 	"stdout",
	// }

	// buf := make([]byte, 1024)
	// for {
	// 	var nr, nw int
	// 	nr, err = stdin.Read(buf)
	// 	// fmt.Println("Read", nr, "error", err)
	// 	if err != nil {
	// 		if err == io.EOF {
	// 			err = nil
	// 		}
	// 		break
	// 	}
	// 	if nr <= 0 {
	// 		break
	// 	}
	// 	succeeded := false
	// 	for i := range outputs {
	// 		// fmt.Println("Writing to ", outputs[i].arg)
	// 		if !outputs[i].failed {
	// 			nw, err = outputs[i].w.Write(buf[0:nr])
	// 			if nr != nw && err == nil {
	// 				err = io.ErrShortWrite
	// 			}
	// 			if err != nil {
	// 				fmt.Fprintf(stderr, "%s: %v", args[i], err)
	// 				outputs[i].failed = true
	// 			} else {
	// 				succeeded = true
	// 			}
	// 		}
	// 	}
	// 	if !succeeded {
	// 		break
	// 	}
	// }

	// for i := range outputs {
	// 	err = outputs[i].w.Close()
	// 	// fmt.Println("Closing", outputs[i].arg, err)
	// }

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
