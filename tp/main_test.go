package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"sync"
	"testing"

	"github.com/kopoli/appkit"
)

type strOp func(string) bool

type checkOp struct {
	what string
	arg  string
	op   strOp
}

type checker struct {
	checks []checkOp
}

func (c *checker) add(what string, op strOp) *checker {
	c.checks = append(c.checks, checkOp{what, "", op})
	return c
}

func (c *checker) addArg(what, arg string, op strOp) *checker {
	c.checks = append(c.checks, checkOp{what, arg, op})
	return c
}

func (c *checker) Err(op strOp) *checker {
	return c.add("error", op)
}

func (c *checker) Out(op strOp) *checker {
	return c.add("output", op)
}

func (c *checker) Option(name string, op strOp) *checker {
	return c.addArg("option", name, op)
}

func (c *checker) File(name string, op strOp) *checker {
	return c.addArg("file", name, op)
}

func (c *checker) Check(err error, output string, opts appkit.Options) error {
	for i := range c.checks {
		ret := true
		input := ""
		switch c.checks[i].what {
		case "error":
			if err == nil {
				err = fmt.Errorf("")
			}
			input = err.Error()
			ret = c.checks[i].op(input)
		case "output":
			input = output
			ret = c.checks[i].op(input)
		case "option":
			input = opts.Get(c.checks[i].arg, "unset")
			ret = c.checks[i].op(input)
		case "file":
			data, err := os.ReadFile(c.checks[i].arg)
			if err != nil {
				input = err.Error()
				ret = false
				break
			}
			input = string(data)
			ret = c.checks[i].op(input)
		}
		if !ret {
			name := runtime.FuncForPC(reflect.ValueOf(c.checks[i].op).Pointer()).Name()
			return fmt.Errorf("op %d:%s type \"%s\" input [%s] failed", i, name, c.checks[i].what, input)
		}
	}
	return nil
}

func is(str string) strOp {
	return func(s string) bool {
		fmt.Println("Should ", str, " be ", s)
		return s == str
	}
}

func isFound(re string) strOp {
	rex := regexp.MustCompile(re)
	return func(s string) bool {
		return rex.MatchString(s)
	}
}

// func not(op strOp) strOp {
// 	return func(s string) bool {
// 		return !op(s)
// 	}
// }

type LockedWriter struct {
	buf bytes.Buffer
	sync.Mutex
}

func (w *LockedWriter) Write(p []byte) (int, error) {
	w.Lock()
	defer w.Unlock()
	return w.buf.Write(p)
}

func (w *LockedWriter) Close() error {
	return nil
}

func Test_Main(t *testing.T) {
	chk := func() *checker {
		return &checker{}
	}

	// split := func(s string) []string {
	// 	return strings.Split(s, " ")
	// }

	tests := []struct {
		name  string
		stdin string
		args  []string
		opts  map[string]string
		check *checker
	}{
		{"Arg -help", "", []string{"-h"}, map[string]string{},
			chk().Out(isFound("write to stdout"))},

		{"Read from stdin", "joops\n", []string{}, map[string]string{},
			chk().Out(isFound("joops"))},
		{"Run command", "here\n", []string{":go run inttest.go print this output"}, map[string]string{},
			chk().Out(isFound("here\nprint this output\nhere"))},
		{"Write file", "first\n", []string{"removethis.txt"}, map[string]string{},
			chk().Out(isFound("first\n")).File("removethis.txt", is("first\n"))},
		{"Append", "second\n", []string{"-append", "removethis.txt"}, map[string]string{},
			chk().Out(is("second\n")).File("removethis.txt", is("first\nsecond\n"))},
		{"Quiet", "output\n", []string{"-quiet"}, map[string]string{},
			chk().Out(is(""))},
		{"Failing command", "joops\n", []string{"-quiet", ":go run inttest.go fail"}, map[string]string{},
			chk().Out(isFound("exit status 1")).Err(isFound("failed write"))},
		{"Command syntax error", "joops\n", []string{"-quiet", ":"}, map[string]string{},
			chk().Out(is(":: invalid command\n"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &LockedWriter{}
			stdout = buf
			stderr = buf

			stdin = bytes.NewBufferString(tt.stdin)

			var err error

			opts := appkit.NewOptions()

			tt.args = append([]string{"progname"}, tt.args...)
			for k, v := range tt.opts {
				opts.Set(k, v)
			}
			err = Main(tt.args, opts)

			out := buf.buf.String()
			err2 := tt.check.Check(err, out, opts)

			optstring := ""
			for _, v := range []string{} {
				optstring += fmt.Sprintf("%s: %s\n", v, opts.Get(v, ""))
			}
			if err2 != nil {
				t.Errorf("Checking failed with %v\nerror %v\noutput: %s\noptions: %s", err2, err, out, optstring)
			}
		})
	}
}
