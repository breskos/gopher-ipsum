package main

import (
	"bytes"
	"strings"
	"testing"
)

func runCLI(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		stdin    string
		code     int
		stdout   string
		stderrIn string
	}{
		{name: "formula", args: []string{"sin(4)+cos(4)"}, stdout: "-1.4104461161715403\n"},
		{name: "left associative", args: []string{"1-2+3"}, stdout: "2\n"},
		{name: "negative zero", args: []string{"0*-1"}, stdout: "0\n"},
		{name: "variables", args: []string{"-var", "r=2", "-var", "h=10", "r*h"}, stdout: "20\n"},
		{name: "variable value is a formula", args: []string{"-var", "x=-pi", "x"}, stdout: "-3.141592653589793\n"},
		{name: "leading minus after --", args: []string{"--", "-1,5"}, stdout: "-1.5\n"},
		{
			name:   "range",
			args:   []string{"-range", "x=-1:1:1", "1/x"},
			stdout: "x\t1/x\n-1\t-1\n0\terror: ipsum: division by zero at column 2: 1 / 0\n1\t1\n",
		},
		{name: "stdin", stdin: "1+1\n\n# comment\n2*3\n", stdout: "2\n6\n"},
		{name: "stdin with error", stdin: "1+1\n1/0\n3\n", code: exitError, stdout: "2\n3\n", stderrIn: "division by zero"},
		{name: "syntax error", args: []string{"1+"}, code: exitError, stderrIn: "unexpected end of formula"},
		{name: "unknown variable", args: []string{"x"}, code: exitError, stderrIn: "unknown variable"},
		{name: "too many args", args: []string{"1", "+", "2"}, code: exitUsage, stderrIn: "too many arguments"},
		{name: "bad var flag", args: []string{"-var", "x", "1"}, code: exitUsage, stderrIn: "expected name=value"},
		{name: "bad var value", args: []string{"-var", "x=abc", "1"}, code: exitUsage, stderrIn: "invalid number"},
		{name: "bad range flag", args: []string{"-range", "x=0:1", "x"}, code: exitUsage, stderrIn: "expected name=from:to:step"},
		{name: "invalid range", args: []string{"-range", "x=0:1:0", "x"}, code: exitUsage, stderrIn: "step must not be zero"},
		{name: "unknown flag", args: []string{"-nope"}, code: exitUsage, stderrIn: "flag provided but not defined"},
		{name: "help", args: []string{"-h"}, stderrIn: "Usage: ipsum"},
		{name: "version", args: []string{"-version"}, stdout: "ipsum dev\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, tt.stdin, tt.args...)
			if code != tt.code {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.code, stderr)
			}
			if stdout != tt.stdout {
				t.Errorf("stdout = %q, want %q", stdout, tt.stdout)
			}
			if !strings.Contains(stderr, tt.stderrIn) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.stderrIn)
			}
		})
	}
}

func TestRunFunctions(t *testing.T) {
	code, stdout, _ := runCLI(t, "", "-functions")
	if code != exitOK {
		t.Fatalf("exit code = %d", code)
	}
	for _, want := range []string{"functions: abs,", "sqrt", "constants: pi = 3.14159"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output %q does not contain %q", stdout, want)
		}
	}
}
