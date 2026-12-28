package ipsum

import (
	"maps"
	"slices"
	"sync"
)

// MaxDepth is the maximum nesting depth of parentheses, function calls and
// unary operators in a formula. Deeper formulas are rejected with
// [ErrSyntax] instead of exhausting the stack.
const MaxDepth = 1000

// Func is a function of one argument that can be called from a formula.
type Func func(x float64) float64

// Vars maps variable names to their values.
type Vars map[string]float64

// Parser parses and evaluates formulas. The zero value is not usable;
// create Parsers with [New].
//
// Functions and constants registered on a Parser only affect that Parser.
// A Parser is safe for concurrent use.
type Parser struct {
	mu     sync.RWMutex
	funcs  map[string]Func
	consts map[string]float64
}

// New returns a Parser with the built-in functions and constants.
func New() *Parser {
	return &Parser{
		funcs:  maps.Clone(builtinFuncs),
		consts: maps.Clone(builtinConsts),
	}
}

var defaultParser = New()

// Eval parses and evaluates expr with the built-in functions and constants.
// It is a shortcut for New().Eval(expr, nil).
func Eval(expr string) (float64, error) {
	return defaultParser.Eval(expr, nil)
}

// AddFunction registers fn under name, replacing a built-in or previously
// registered function of the same name. name must be an identifier
// (a letter or '_' followed by letters, digits or '_').
//
// Functions are resolved when a formula is compiled, so already compiled
// [Expr] values are not affected.
func (p *Parser) AddFunction(name string, fn Func) error {
	if !isIdentifier(name) {
		return newError(ErrInvalidArgument, 0, "invalid function name %q", name)
	}
	if fn == nil {
		return newError(ErrInvalidArgument, 0, "function %q is nil", name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.funcs[name] = fn
	return nil
}

// RemoveFunction unregisters the function name. It reports whether the
// function existed.
func (p *Parser) RemoveFunction(name string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.funcs[name]
	delete(p.funcs, name)
	return ok
}

// Functions returns the names of all registered functions in sorted order.
func (p *Parser) Functions() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Sorted(maps.Keys(p.funcs))
}

// SetConstant defines a named constant such as "pi". Variables passed to
// [Expr.Eval] take precedence over constants of the same name.
func (p *Parser) SetConstant(name string, value float64) error {
	if !isIdentifier(name) {
		return newError(ErrInvalidArgument, 0, "invalid constant name %q", name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consts[name] = value
	return nil
}

// Constants returns a copy of all defined constants.
func (p *Parser) Constants() map[string]float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return maps.Clone(p.consts)
}

// Eval parses expr and evaluates it with vars, which may be nil.
func (p *Parser) Eval(expr string, vars Vars) (float64, error) {
	e, err := p.Compile(expr)
	if err != nil {
		return 0, err
	}
	return e.Eval(vars)
}

// Compile parses expr into an [Expr] that can be evaluated many times with
// different variable values.
func (p *Parser) Compile(expr string) (*Expr, error) {
	toks, err := tokenize(expr)
	if err != nil {
		return nil, err
	}
	// Functions are resolved while parsing, so the read lock is held until
	// the tree is built; constants are copied into the Expr.
	p.mu.RLock()
	ps := &parseState{toks: toks, funcs: p.funcs}
	root, err := ps.parseExpression()
	consts := maps.Clone(p.consts)
	p.mu.RUnlock()
	if err != nil {
		return nil, err
	}
	if t := ps.peek(); t.kind != tokEOF {
		return nil, newError(ErrSyntax, t.pos, "unexpected %s", t.describe())
	}
	return &Expr{src: expr, root: root, consts: consts}, nil
}

// MustCompile is like [Parser.Compile] but panics on error. It simplifies
// initialization of global variables holding fixed formulas.
func (p *Parser) MustCompile(expr string) *Expr {
	e, err := p.Compile(expr)
	if err != nil {
		panic(err)
	}
	return e
}

// Expr is a compiled formula. It is immutable and safe for concurrent use.
type Expr struct {
	src    string
	root   node
	consts map[string]float64
}

// Eval evaluates the formula. vars may be nil if the formula uses no
// variables.
func (e *Expr) Eval(vars Vars) (float64, error) {
	return e.root.eval(&env{vars: vars, consts: e.consts})
}

// String returns the source text the Expr was compiled from.
func (e *Expr) String() string { return e.src }

// Variables returns the sorted, de-duplicated names of all variables and
// constants referenced by the formula.
func (e *Expr) Variables() []string {
	seen := map[string]struct{}{}
	e.root.walk(func(n node) {
		if v, ok := n.(*varNode); ok {
			seen[v.name] = struct{}{}
		}
	})
	return slices.Sorted(maps.Keys(seen))
}

// parseState is a recursive-descent parser over a token slice.
type parseState struct {
	toks  []token
	i     int
	depth int
	funcs map[string]Func
}

func (ps *parseState) peek() token { return ps.toks[ps.i] }

func (ps *parseState) next() token {
	t := ps.toks[ps.i]
	if t.kind != tokEOF {
		ps.i++
	}
	return t
}

func (ps *parseState) enter(pos int) error {
	ps.depth++
	if ps.depth > MaxDepth {
		return newError(ErrSyntax, pos, "formula is nested deeper than %d levels", MaxDepth)
	}
	return nil
}

func (ps *parseState) leave() { ps.depth-- }

// expression = term { ("+" | "-") term } .
func (ps *parseState) parseExpression() (node, error) {
	left, err := ps.parseTerm()
	if err != nil {
		return nil, err
	}
	for {
		op := ps.peek()
		if op.kind != tokPlus && op.kind != tokMinus {
			return left, nil
		}
		ps.next()
		right, err := ps.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &binaryNode{op: op.kind, l: left, r: right, pos: op.pos}
	}
}

// term = unary { ("*" | "/") unary } .
func (ps *parseState) parseTerm() (node, error) {
	left, err := ps.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		op := ps.peek()
		if op.kind != tokStar && op.kind != tokSlash {
			return left, nil
		}
		ps.next()
		right, err := ps.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &binaryNode{op: op.kind, l: left, r: right, pos: op.pos}
	}
}

// unary = ("+" | "-") unary | primary .
func (ps *parseState) parseUnary() (node, error) {
	t := ps.peek()
	if t.kind != tokPlus && t.kind != tokMinus {
		return ps.parsePrimary()
	}
	ps.next()
	if err := ps.enter(t.pos); err != nil {
		return nil, err
	}
	defer ps.leave()
	x, err := ps.parseUnary()
	if err != nil {
		return nil, err
	}
	if t.kind == tokPlus {
		return x, nil
	}
	if n, ok := x.(*numberNode); ok {
		return &numberNode{val: -n.val}, nil
	}
	return &negNode{x: x}, nil
}

// primary = number | identifier "(" expression ")" | identifier
//
//	| "{" identifier "}" | "(" expression ")" .
func (ps *parseState) parsePrimary() (node, error) {
	t := ps.next()
	switch t.kind {
	case tokNumber:
		return &numberNode{val: t.num}, nil
	case tokVar:
		return &varNode{name: t.text, pos: t.pos}, nil
	case tokIdent:
		fn, isFunc := ps.funcs[t.text]
		if ps.peek().kind != tokLParen {
			if isFunc {
				return nil, newError(ErrSyntax, t.pos, "function %s must be called with parentheses, e.g. %s(x)", t.text, t.text)
			}
			return &varNode{name: t.text, pos: t.pos}, nil
		}
		if !isFunc {
			return nil, newError(ErrUnknownFunction, t.pos, "%q is not defined", t.text)
		}
		ps.next() // "("
		arg, err := ps.parseGroup(t.pos)
		if err != nil {
			return nil, err
		}
		return &callNode{name: t.text, fn: fn, arg: arg, pos: t.pos}, nil
	case tokLParen:
		return ps.parseGroup(t.pos)
	case tokEOF:
		return nil, newError(ErrSyntax, t.pos, "unexpected end of formula, expected a number, variable, function or '('")
	default:
		return nil, newError(ErrSyntax, t.pos, "unexpected %s, expected a number, variable, function or '('", t.describe())
	}
}

// parseGroup parses the expression after an opening parenthesis at
// column open and consumes the matching closing parenthesis.
func (ps *parseState) parseGroup(open int) (node, error) {
	if err := ps.enter(open); err != nil {
		return nil, err
	}
	defer ps.leave()
	x, err := ps.parseExpression()
	if err != nil {
		return nil, err
	}
	if t := ps.next(); t.kind != tokRParen {
		return nil, newError(ErrSyntax, t.pos, "expected ')' to close '(' at column %d, found %s", open, t.describe())
	}
	return x, nil
}
