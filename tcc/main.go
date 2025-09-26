package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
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
	prog := opts.Get("program-name", "tp")
	colors := strings.Join(GetColors(), ", ")
	helpstr := fmt.Sprintf(`Colorize lines from stdin with regular expressions

The color names come from github.com/mgutz/ansi

Color syntax: <color>+[bBuish]:<color>+[h]
Possible colors: %s, 1-256

If color name is empty, palette color for that position will be used.

Examples:
  Colorize lines:
    echo hello | %s white+b:red+h/hello`, colors, prog)

	base := appkit.NewCommand(nil, "", helpstr)

	base.Flags.SetOutput(stderr)
	optVersion := base.Flags.Bool("version", false, "Display version")
	base.Flags.BoolVar(optVersion, "v", false, "Display version")
	optVerbose := base.Flags.Bool("verbose", false, "Print verbose output")
	base.Flags.BoolVar(optVerbose, "V", false, "Print verbose output")

	optSeparator := base.Flags.String("color-separator", "/", "Separator for color name and regexp")
	base.Flags.StringVar(optSeparator, "c", "/", "Separator for color name and regexp")

	optPalette := base.Flags.String("palette", "default", "Select palette for pre-defined colors")
	base.Flags.StringVar(optPalette, "p", "default", "Select palette for pre-defined colors")

	optListPalettes := base.Flags.Bool("list-palettes", false, "List palettes")
	base.Flags.BoolVar(optListPalettes, "l", false, "List palettes")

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
		opts.Set("verbose", "t")
	}

	opts.Set("palette", *optPalette)

	if *optListPalettes {
		opts.Set("list-palettes", "t")
		return nil
	}

	opts.Set("color-separator", *optSeparator)

	args = appkit.SplitArguments(opts.Get("cmdline-args", ""))
	if len(args) == 0 {
		showHelp("No arguments given")
		return nil
	}

	return nil
}

var paletteExp = regexp.MustCompile("p([0-9]+)(\\+.+)?")

func parsePaletteExpression(exp string, index int, palette *Palette) string {
	if exp == "" {
		return ColorCode(palette.Colors[index%len(palette.Colors)])
	}

	return ""
}

func parseRegexps(args []string, separator string, palette *Palette) ([]Color, error) {
	ret := make([]Color, len(args))
	for i := range args {
		cre := strings.Split(args[i], separator)
		var err error
		if len(cre) != 2 {
			return nil, fmt.Errorf("invalid color-regexp pair: %v", args[i])
		}

		parts := paletteExp.FindAllStringSubmatch(cre[0], -1)

		var color string
		if cre[0] == "" {
			color = palette.Colors[i%len(palette.Colors)]
		} else if len(parts) > 0 {
			subparts := parts[0]
			pi, err := strconv.Atoi(subparts[1])
			if err != nil {
				return nil, fmt.Errorf("invalid palette position: %v", err)
			}
			color = palette.Colors[pi%len(palette.Colors)]

			// Transplant the possible effect
			if len(subparts) == 3 {
				s := strings.Split(color, "+")
				color = s[0] + subparts[2]
			}
		} else {
			color = cre[0]
		}
		ret[i].Color = ColorCode(color)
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

	if opts.IsSet("list-palettes") {
		verbose := opts.IsSet("verbose")
		fmt.Fprintln(stdout, "Palettes:")
		for k, v := range Palettes {
			fmt.Fprintf(stdout, "%s: %s\n", k, v.Demo(verbose))
		}
		return nil
	}

	args = appkit.SplitArguments(opts.Get("cmdline-args", ""))

	c, err := parseRegexps(args,
		opts.Get("color-separator", "/"),
		GetPalette(opts.Get("palette", "default")),
	)
	if err != nil {
		return err
	}

	wr := NewHighlightWriter(c, stdout)
	_, err = io.Copy(wr, stdin)
	if err != nil {
		return err
	}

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
			_, _ = fmt.Fprintf(stderr, "Error: %s%s: %s\n",
				message, strings.Join(arg, " "), err)
			os.Exit(1)
		}
	}

	err := Main(os.Args, opts)
	fault(err, "")

	os.Exit(0)
}
