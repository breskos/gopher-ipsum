// Package ipsum is a small, dependency-free parser and evaluator for
// mathematical formulas such as "sin(4) + cos(4)" or "2 * -(x + 1) / 3".
//
// It is a Go reimplementation of the PHP library ipsum
// (https://github.com/breskos/ipsum) with the bugs of the original fixed:
// operators are left-associative, unary minus works on any operand, the
// function table is per Parser instead of global, variables are bound
// directly instead of being substituted into the source text, and errors are
// returned instead of terminating the process.
//
// # Quick start
//
//	v, err := ipsum.Eval("sin(4) + cos(4)")
//
// # Grammar
//
// Formulas are parsed by a recursive-descent parser for this grammar
// (EBNF, whitespace between tokens is ignored):
//
//	expression = term { ("+" | "-") term } .
//	term       = unary { ("*" | "/") unary } .
//	unary      = ("+" | "-") unary | primary .
//	primary    = number
//	           | identifier "(" expression ")"   (* function call *)
//	           | identifier                      (* variable or constant *)
//	           | "{" identifier "}"              (* variable, legacy syntax *)
//	           | "(" expression ")" .
//	number     = digits [ ("." | ",") digits ] [ exponent ]
//	           | "." digits [ exponent ] .
//	exponent   = ("e" | "E") [ "+" | "-" ] digits .
//	identifier = letter { letter | digit | "_" } .
//
// "*" and "/" bind tighter than "+" and "-"; all binary operators are
// left-associative, so "8 / 4 / 2" is 1 and "1 - 2 + 3" is 2. A comma may
// be used as decimal separator ("1,5" == 1.5).
//
// # Functions and constants
//
// Every Parser starts with the built-in functions abs, acos, asin, atan,
// ceil, cos, exp, floor, ln, log10, log2, round, sin, sqrt and tan and the
// constants pi and e. Further single-argument functions and constants can be
// registered with [Parser.AddFunction] and [Parser.SetConstant]; they only
// affect the Parser they were added to.
//
// # Variables
//
// Any identifier that is not followed by "(" is a variable. Its value is
// looked up in the [Vars] passed to [Expr.Eval] first and in the parser's
// constants second. [Expr.Sample] evaluates a formula over a range of values
// for one variable, e.g. to plot a graph.
//
// # Errors
//
// All errors returned while parsing or evaluating are of type [*Error] and
// wrap one of the sentinel errors such as [ErrSyntax] or
// [ErrDivisionByZero], so they can be inspected with [errors.Is] and
// [errors.As].
//
// # Concurrency
//
// A Parser may be used from multiple goroutines. A compiled [Expr] is
// immutable and safe for concurrent evaluation; it keeps the functions and
// constants that were registered when it was compiled.
package ipsum
