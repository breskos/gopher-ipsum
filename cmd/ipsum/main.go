// Command ipsum evaluates mathematical formulas from the command line.
//
// Usage:
//
//	ipsum [flags] [formula]
//
// Without a formula argument, ipsum reads one formula per line from standard
// input. Examples:
//
//	ipsum 'sin(4) + cos(4)'
//	ipsum -var r=2 'pi * r * r'
//	ipsum -range x=0:10:0.5 'sin(x) + cos(x)'
//	echo '1 - 2 + 3' | ipsum
//	ipsum -- '-1 + 2'
//
// Use -- before a formula that starts with '-' so that it is not taken for a
// flag. Exit status is 0 on success, 1 if a formula could not be evaluated
// and 2 for invalid command-line arguments.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"

	ipsum "github.com/breskos/gopher-ipsum"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = ""

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // a formula could not be evaluated
	exitUsage = 2 // invalid command line
)

// varFlags collects repeated -var name=value flags.
type varFlags ipsum.Vars

func (v varFlags) String() string { return "" }

func (v varFlags) Set(s string) error {
	name, value, ok := strings.Cut(s, "=")
	if !ok {
		return errors.New("expected name=value")
	}
	f, err := parseNumber(value)
	if err != nil {
		return err
	}
	v[strings.TrimSpace(name)] = f
	return nil
}

// rangeFlag parses -range name=from:to:step.
type rangeFlag struct {
	set bool
	r   ipsum.Range
}

func (f *rangeFlag) String() string { return "" }

func (f *rangeFlag) Set(s string) error {
	name, spec, ok := strings.Cut(s, "=")
	parts := strings.Split(spec, ":")
	if !ok || len(parts) != 3 {
		return errors.New("expected name=from:to:step, e.g. x=0:10:0.5")
	}
	var nums [3]float64
	for i, p := range parts {
		v, err := parseNumber(p)
		if err != nil {
			return err
		}
		nums[i] = v
	}
	f.set = true
	f.r = ipsum.Range{Var: strings.TrimSpace(name), From: nums[0], To: nums[1], Step: nums[2]}
	return nil
}

// parseNumber accepts the same numbers as formulas, including "pi" and
// negative values.
func parseNumber(s string) (float64, error) {
	v, err := ipsum.Eval(s)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", strings.TrimSpace(s))
	}
	return v, nil
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ipsum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	vars := varFlags{}
	var rng rangeFlag
	showVersion := fs.Bool("version", false, "print version and exit")
	listFuncs := fs.Bool("functions", false, "list the available functions and constants and exit")
	fs.Var(vars, "var", "define a variable as `name=value` (repeatable)")
	fs.Var(&rng, "range", "evaluate over a range, given as `name=from:to:step`")
	fs.Usage = func() {
		fmt.Fprint(stderr, `Usage: ipsum [flags] [formula]

Evaluates a mathematical formula. Without a formula argument, one formula
per line is read from standard input.

Examples:
  ipsum 'sin(4) + cos(4)'
  ipsum -var r=2 'pi * r * r'
  ipsum -range x=0:10:0.5 'sin(x) + cos(x)'
  ipsum -- '-1 + 2'      (use -- before a formula that starts with '-')

Flags:
`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	p := ipsum.New()
	switch {
	case *showVersion:
		fmt.Fprintln(stdout, "ipsum", buildVersion())
		return exitOK
	case *listFuncs:
		fmt.Fprintln(stdout, "functions:", strings.Join(p.Functions(), ", "))
		consts := p.Constants()
		names := make([]string, 0, len(consts))
		for _, name := range []string{"pi", "e"} {
			names = append(names, fmt.Sprintf("%s = %s", name, format(consts[name])))
		}
		fmt.Fprintln(stdout, "constants:", strings.Join(names, ", "))
		return exitOK
	}

	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "ipsum: too many arguments; quote the formula, e.g. ipsum '1 + 2'")
		return exitUsage
	}
	if fs.NArg() == 1 {
		return evaluate(p, fs.Arg(0), ipsum.Vars(vars), rng, stdout, stderr)
	}

	status := exitOK
	sc := bufio.NewScanner(stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if evaluate(p, line, ipsum.Vars(vars), rng, stdout, stderr) != exitOK {
			status = exitError
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(stderr, "ipsum:", err)
		return exitError
	}
	return status
}

func evaluate(p *ipsum.Parser, formula string, vars ipsum.Vars, rng rangeFlag, stdout, stderr io.Writer) int {
	expr, err := p.Compile(formula)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	if !rng.set {
		v, err := expr.Eval(vars)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		fmt.Fprintln(stdout, format(v))
		return exitOK
	}

	points, err := expr.Sample(rng.r, vars)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	w := bufio.NewWriter(stdout)
	fmt.Fprintf(w, "%s\t%s\n", rng.r.Var, formula)
	for _, pt := range points {
		y := format(pt.Y)
		if pt.Err != nil {
			y = "error: " + pt.Err.Error()
		}
		fmt.Fprintf(w, "%s\t%s\n", format(pt.X), y)
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintln(stderr, "ipsum:", err)
		return exitError
	}
	return exitOK
}

func format(v float64) string {
	if v == 0 {
		v = 0 // print -0 as 0
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}
