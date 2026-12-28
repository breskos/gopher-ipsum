package ipsum

import (
	"math"
	"strconv"
)

// env is the evaluation environment of one Expr.Eval call.
type env struct {
	vars   Vars
	consts map[string]float64
}

type node interface {
	eval(e *env) (float64, error)
	// walk calls fn for every node in the tree, depth first.
	walk(fn func(node))
}

type numberNode struct{ val float64 }

func (n *numberNode) eval(*env) (float64, error) { return n.val, nil }
func (n *numberNode) walk(fn func(node))         { fn(n) }

type varNode struct {
	name string
	pos  int
}

func (n *varNode) eval(e *env) (float64, error) {
	if v, ok := e.vars[n.name]; ok {
		return v, nil
	}
	if v, ok := e.consts[n.name]; ok {
		return v, nil
	}
	return 0, newError(ErrUnknownVariable, n.pos, "%s has no value", strconv.Quote(n.name))
}
func (n *varNode) walk(fn func(node)) { fn(n) }

type negNode struct{ x node }

func (n *negNode) eval(e *env) (float64, error) {
	v, err := n.x.eval(e)
	return -v, err
}
func (n *negNode) walk(fn func(node)) { fn(n); n.x.walk(fn) }

type binaryNode struct {
	op   tokenKind
	l, r node
	pos  int // column of the operator
}

func (n *binaryNode) eval(e *env) (float64, error) {
	l, err := n.l.eval(e)
	if err != nil {
		return 0, err
	}
	r, err := n.r.eval(e)
	if err != nil {
		return 0, err
	}
	var v float64
	switch n.op {
	case tokPlus:
		v = l + r
	case tokMinus:
		v = l - r
	case tokStar:
		v = l * r
	case tokSlash:
		if r == 0 {
			return 0, newError(ErrDivisionByZero, n.pos, "%s / %s", formatFloat(l), formatFloat(r))
		}
		v = l / r
	default:
		panic("ipsum: unknown binary operator")
	}
	if !isFinite(v) && isFinite(l) && isFinite(r) {
		return 0, newError(ErrMath, n.pos, "result of %s %s %s overflows float64",
			formatFloat(l), opSymbol(n.op), formatFloat(r))
	}
	return v, nil
}
func (n *binaryNode) walk(fn func(node)) { fn(n); n.l.walk(fn); n.r.walk(fn) }

type callNode struct {
	name string
	fn   Func
	arg  node
	pos  int
}

func (n *callNode) eval(e *env) (float64, error) {
	x, err := n.arg.eval(e)
	if err != nil {
		return 0, err
	}
	v := n.fn(x)
	if !isFinite(v) && isFinite(x) {
		return 0, newError(ErrMath, n.pos, "%s(%s) is not a finite number", n.name, formatFloat(x))
	}
	return v, nil
}
func (n *callNode) walk(fn func(node)) { fn(n); n.arg.walk(fn) }

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func formatFloat(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

func opSymbol(k tokenKind) string {
	switch k {
	case tokPlus:
		return "+"
	case tokMinus:
		return "-"
	case tokStar:
		return "*"
	case tokSlash:
		return "/"
	}
	return "?"
}
