// Package cli is the hoistwright command line: each command reads its building file and
// options, works, and writes to the output it is given, so tests can drive it as a user
// would.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	"github.com/craftbyte-dev/hoistwright/version"
)

// The exit codes every command uses.
const (
	OK       = 0
	Failed   = 1 // an input could not be read or a result could not be found
	Usage    = 2 // the command line could not be run
	Findings = 3 // the command ran and found the design wanting
)

// errFindings is returned by a command that ran and found something to look at.
var errFindings = errors.New("findings")

type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

type command struct {
	summary string
	usage   string
	run     func(e env, args []string) error
}

var commands = map[string]command{}

func register(name string, c command) { commands[name] = c }

// Run runs one command line and returns its exit code.
func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := env{stdin: stdin, stdout: stdout, stderr: stderr}
	if len(argv) == 0 {
		fmt.Fprint(stderr, overview())
		return Usage
	}
	name, rest := argv[0], argv[1:]
	switch name {
	case "--version", "version":
		fmt.Fprintf(stdout, "hoistwright %s\n", version.Number)
		return OK
	case "help", "--help", "-h":
		return help(e, rest)
	}
	c, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "hoistwright: no command %q\n\n%s", name, overview())
		return Usage
	}
	err := c.run(e, rest)
	var ue usageError
	switch {
	case err == nil:
		return OK
	case errors.Is(err, errFindings):
		return Findings
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(stdout, "usage: %s\n", c.usage)
		return OK
	case errors.As(err, &ue):
		fmt.Fprintf(stderr, "hoistwright %s: %s\nusage: %s\n", name, err, c.usage)
		return Usage
	}
	fmt.Fprintf(stderr, "hoistwright %s: %s\n", name, err)
	return Failed
}

func overview() string {
	var b strings.Builder
	b.WriteString("usage: hoistwright <command> [options] <building.json>\n\ncommands:\n")
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "  %-12s %s\n", n, commands[n].summary)
	}
	b.WriteString("\nhoistwright help <command> shows a command's options; hoistwright help files, units or uses the reference.\n")
	return b.String()
}

func help(e env, rest []string) int {
	if len(rest) == 0 {
		fmt.Fprint(e.stdout, overview())
		return OK
	}
	if topic, ok := topics[rest[0]]; ok {
		topic(e.stdout)
		return OK
	}
	c, ok := commands[rest[0]]
	if !ok {
		fmt.Fprintf(e.stderr, "hoistwright help: no command %q\n", rest[0])
		return Usage
	}
	fmt.Fprintf(e.stdout, "%s\n\nusage: %s\n", c.summary, c.usage)
	if ex, ok := examples[rest[0]]; ok {
		fmt.Fprintf(e.stdout, "example: %s\n", ex)
	}
	if opts := optionsOf(rest[0]); len(opts) > 0 {
		fmt.Fprintln(e.stdout, "\noptions:")
		for _, f := range opts {
			line := "  --" + f.Name
			if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "[]" {
				line += " " + f.DefValue
			}
			fmt.Fprintf(e.stdout, "%-24s %s\n", line, f.Usage)
		}
	}
	return OK
}

// defined keeps the last flag set each command made, so help and completion can list a
// command's options without each command listing them twice.
var defined = struct {
	sync.Mutex
	sets map[string]*flag.FlagSet
}{sets: map[string]*flag.FlagSet{}}

// flags makes a flag set whose errors come back as usage errors rather than printing.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	defined.Lock()
	defined.sets[name] = fs
	defined.Unlock()
	return fs
}

// optionsOf runs a command for its help alone, which defines its options and stops, and
// returns them in order of name.
func optionsOf(name string) []*flag.Flag {
	c, ok := commands[name]
	if !ok {
		return nil
	}
	_ = c.run(env{stdin: strings.NewReader(""), stdout: io.Discard, stderr: io.Discard}, []string{"-h"})
	defined.Lock()
	fs := defined.sets[name]
	defined.Unlock()
	var out []*flag.Flag
	if fs != nil {
		fs.VisitAll(func(f *flag.Flag) { out = append(out, f) })
	}
	return out
}

// parse reads options and returns the one building file named after them.
func parse(fs *flag.FlagSet, args []string) (string, error) {
	files, err := manyFiles(fs, args)
	if err != nil {
		return "", err
	}
	if len(files) != 1 {
		return "", usagef("give one building file, not %d", len(files))
	}
	return files[0], nil
}

// manyFiles reads options and returns the files named among them, in order. Options may
// come after the files too, as people type them.
func manyFiles(fs *flag.FlagSet, args []string) ([]string, error) {
	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usagef("%v", err)
		}
		args = fs.Args()
		if len(args) == 0 {
			return files, nil
		}
		files = append(files, args[0])
		args = args[1:]
	}
}
