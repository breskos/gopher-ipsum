# Changelog

All notable changes to this project are documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-28

### Added

- Go reimplementation of the PHP formula parser
  [breskos/ipsum](https://github.com/breskos/ipsum): `Eval`, `Parser`,
  `Parser.Compile`, `Expr.Eval`, `Expr.Sample` (replaces the PHP `Calculator`).
- Variables as bare identifiers (`x`) and in the legacy syntax (`{x}`).
- Constants `pi` and `e`, `Parser.SetConstant`.
- Built-in functions `abs`, `asin`, `acos`, `atan`, `floor`, `ceil`, `round`,
  `log2` in addition to the original `sin`, `cos`, `tan`, `sqrt`, `exp`, `ln`,
  `log10`.
- Scientific notation (`1e-3`) and numbers with a leading dot (`.5`).
- Typed errors (`*Error` with column) wrapping sentinel errors.
- `ipsum` command-line tool with `-var`, `-range` and stdin input.

### Fixed (compared to the PHP version)

- Subtraction and division were right-associative: `1-2+3` gave `-4`,
  `8/4/2` gave `4`.
- Unary minus in front of parentheses or functions inside a term was
  evaluated wrongly: `2*-(3)` gave `-3`.
- Tabs were not treated as whitespace (`'\t'` in single quotes), which made the
  parser stop early and return a partial result.
- The decimal comma only worked for positive numbers: `-1,5` gave `-1`.
- Malformed numbers (`1.2.3`), trailing tokens (`2 3`), unknown characters,
  empty parentheses and wrongly ordered parentheses were silently accepted.
- A function name followed by whitespace (`sin (1)`) was not recognized; an
  identifier without `(` caused an endless loop.
- The Calculator substituted the variable into the source text, which broke
  identifiers containing the variable name (`exp(x)` → `e0p(0)`) and values
  printed in scientific notation near zero.
- The Calculator lost the last point to accumulated rounding errors and looped
  forever for a step of zero or a negative step.
- `Calculator::addFunction()` crashed before the first `calculate()` call.
- `Lexer::setFunctions()` referenced undefined variables and had no effect.
- The function table was global and shared by all parsers.
- Errors terminated the whole program via `exit()`.
- Domain errors (`sqrt(-1)`, `ln(0)`) silently produced `NAN`/`-INF`.
- Error messages were missing spaces and a closing parenthesis.

[Unreleased]: https://github.com/breskos/gopher-ipsum/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/breskos/gopher-ipsum/releases/tag/v1.0.0
