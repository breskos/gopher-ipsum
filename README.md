# gopher-ipsum

[![CI](https://github.com/breskos/gopher-ipsum/actions/workflows/ci.yml/badge.svg)](https://github.com/breskos/gopher-ipsum/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/breskos/gopher-ipsum.svg)](https://pkg.go.dev/github.com/breskos/gopher-ipsum)
[![Go Report Card](https://goreportcard.com/badge/github.com/breskos/gopher-ipsum)](https://goreportcard.com/report/github.com/breskos/gopher-ipsum)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

A small, fast and dependency-free **formula parser and evaluator for Go**.

```go
v, err := ipsum.Eval("sin(4) + cos(4)") // -1.4104461161715403
```

gopher-ipsum is a Go reimplementation of the PHP library
[ipsum](https://github.com/breskos/ipsum), with the bugs of the original fixed
(see [What changed compared to the PHP version](#what-changed-compared-to-the-php-version)).

## Features

- `+ - * /`, parentheses and unary minus with correct precedence and
  left-associativity (`8 / 4 / 2 == 1`, `1 - 2 + 3 == 2`)
- Built-in functions: `sin cos tan asin acos atan sqrt exp ln log10 log2 abs floor ceil round`
- Built-in constants: `pi`, `e`
- Your own single-argument functions and constants, per parser
- Variables (`x`, or `{x}` as in the PHP version) and compile-once, evaluate-many expressions
- Sampling a formula over a range of values, e.g. to plot a graph
- Decimal point or decimal comma (`1.5` or `1,5`) and scientific notation (`1e-3`)
- Precise, typed errors with column numbers; never panics, never calls `os.Exit`
- Safe for concurrent use; fuzz-tested; no dependencies outside the standard library

## Installation

Library:

```sh
go get github.com/breskos/gopher-ipsum
```

Command-line tool:

```sh
go install github.com/breskos/gopher-ipsum/cmd/ipsum@latest
```

Requires Go 1.23 or newer.

## Usage

### Evaluate a formula

```go
package main

import (
	"fmt"
	"log"

	ipsum "github.com/breskos/gopher-ipsum"
)

func main() {
	v, err := ipsum.Eval("2 * (3 + 4) - sqrt(16)")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(v) // 10
}
```

### Custom functions and constants

Functions and constants are registered on a `Parser` and only affect that
parser.

```go
p := ipsum.New()
_ = p.AddFunction("div2", func(x float64) float64 { return x / 2 })
_ = p.SetConstant("c", 299792458)

v, err := p.Eval("div2(c) / 1000", nil) // 149896.229
```

### Variables and compiled expressions

Compile a formula once and evaluate it as often as you like. A compiled `Expr`
is immutable and can be shared between goroutines.

```go
area := ipsum.New().MustCompile("pi * r * r")

v, err := area.Eval(ipsum.Vars{"r": 2}) // 12.566370614359172
fmt.Println(area.Variables())           // [pi r]
```

### Sampling over a range

`Sample` replaces the PHP `Calculator`. It evaluates a formula for
`From, From+Step, …, To`. A point where the formula is undefined does not
abort the whole series; its error is reported in `Point.Err`.

```go
e := ipsum.New().MustCompile("1 / x")
points, err := e.Sample(ipsum.Range{Var: "x", From: -1, To: 1, Step: 0.5}, nil)
for _, p := range points {
	if p.Err != nil {
		fmt.Printf("x=%v undefined\n", p.X) // x=0
		continue
	}
	fmt.Printf("x=%v y=%v\n", p.X, p.Y)
}
```

### Error handling

Every error is an `*ipsum.Error` with a 1-based column and wraps one of the
sentinel errors `ErrSyntax`, `ErrUnknownFunction`, `ErrUnknownVariable`,
`ErrDivisionByZero`, `ErrMath` (e.g. `sqrt(-1)`, `ln(0)`, overflow) or
`ErrInvalidArgument`.

```go
_, err := ipsum.Eval("2 * (3 + 4")
fmt.Println(err)
// ipsum: syntax error at column 11: expected ')' to close '(' at column 5, found end of formula

if errors.Is(err, ipsum.ErrSyntax) { /* ... */ }

var ie *ipsum.Error
if errors.As(err, &ie) {
	fmt.Println(ie.Pos) // 11
}
```

## Command-line tool

```console
$ ipsum 'sin(4) + cos(4)'
-1.4104461161715403

$ ipsum -var r=2 'pi * r * r'
12.566370614359172

$ ipsum -range x=0:1:0.25 'x * x'
x	x * x
0	0
0.25	0.0625
0.5	0.25
0.75	0.5625
1	1

$ printf '1 - 2 + 3\n8 / 4 / 2\n' | ipsum
2
1

$ ipsum -- '-1,5 * 2'      # use -- if the formula starts with '-'
-3
```

`ipsum -h` lists all flags, `ipsum -functions` the available functions and
constants. The exit status is 0 on success, 1 if a formula could not be
evaluated and 2 for invalid arguments.

## Grammar

```ebnf
expression = term { ("+" | "-") term } .
term       = unary { ("*" | "/") unary } .
unary      = ("+" | "-") unary | primary .
primary    = number
           | identifier "(" expression ")"   (* function call *)
           | identifier                      (* variable or constant *)
           | "{" identifier "}"              (* variable, legacy syntax *)
           | "(" expression ")" .
number     = digits [ ("." | ",") digits ] [ exponent ] | "." digits [ exponent ] .
exponent   = ("e" | "E") [ "+" | "-" ] digits .
identifier = letter { letter | digit | "_" } .
```

Whitespace between tokens is ignored. Function names are case-sensitive.
Formulas may be nested at most `ipsum.MaxDepth` (1000) levels deep.

## What changed compared to the PHP version

The PHP original had a number of bugs, some of them quite well hidden. All of
them are fixed here and covered by regression tests in
[`regression_test.go`](regression_test.go).

| Formula / situation | PHP ipsum | gopher-ipsum |
| --- | --- | --- |
| `1 - 2 + 3` | `-4` (parsed as `1 - (2 + 3)`, right-recursive grammar) | `2` |
| `8 / 4 / 2` | `4` (parsed as `8 / (4 / 2)`) | `1` |
| `2 * -(3)`, `2 * -sqrt(4)` | `-3`, `-2` (unary minus only for literals) | `-6`, `-4` |
| `1<TAB>+ 2` | `1` (`'\t'` in single quotes is not a tab) | `3` |
| `-1,5` | `-1` (decimal comma only for positive numbers) | `-1.5` |
| `1.2.3` | `1.2` | syntax error |
| `2 3`, `2(3)`, `1 + 2 $ 3` | `2`, `2`, `3` (rest silently ignored) | syntax error |
| `()`, `)(` | `0` | syntax error |
| `sin (0)` | error: function `"sin "` does not exist | `0` |
| `sin 1`, `pi` | endless loop | clear error / `π` |
| Calculator with variable `x` in `exp(x)` | `x` replaced inside `exp` → `e0p(0)` | variables are bound, not substituted |
| Calculator near 0 | `-1.38E-16` was cut at `E` → wrong result | exact |
| Calculator `0 … 0.3` step `0.1` | last point lost to rounding | `0, 0.1, 0.2, 0.3` |
| Calculator step `0` or negative | endless loop | `ErrInvalidArgument`; descending ranges supported |
| `Calculator::addFunction()` before `calculate()` | fatal error (parser is `null`) | `Parser.AddFunction` anytime |
| `Lexer::setFunctions()` | used undefined variables, did nothing | `AddFunction` / `RemoveFunction` |
| Functions added to one parser | visible in every parser (static table) | per parser |
| Any error | printed to stdout and `exit()` of the whole program | returned as `error` |
| `sqrt(-1)`, `ln(0)` | `NAN`, `-INF` | `ErrMath` |
| PHP 8 | does not run (PHP 4 style constructors) | – |

## Development

```sh
make test    # go test -race ./...
make lint    # golangci-lint run
make fuzz    # run the fuzzer for 30s
make cover   # coverage report
```

Contributions are welcome — please read [CONTRIBUTING.md](CONTRIBUTING.md).
Security issues: see [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE) © Alexander Bresk
