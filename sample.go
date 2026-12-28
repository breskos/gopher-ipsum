package ipsum

import (
	"maps"
	"math"
)

// MaxSamplePoints is the maximum number of points [Expr.Sample] produces.
const MaxSamplePoints = 10_000_000

// Range describes the values a variable takes in [Expr.Sample]: From, then
// From+Step, From+2*Step, ... up to and including To.
//
// Step must not be zero and must point from From towards To; a negative
// Step samples a descending range. If From equals To a single point is
// produced.
type Range struct {
	Var      string
	From, To float64
	Step     float64
}

// Point is one sample of a formula: Y is the value at X. If the formula is
// undefined at X (for example because of a division by zero), Err is set
// and Y is NaN.
type Point struct {
	X, Y float64
	Err  error
}

// Sample evaluates the formula for every value of r.Var in r. vars provides
// values for further variables and may be nil; r.Var overrides an entry of
// the same name in vars.
//
// The values of r.Var are computed as From + i*Step rather than by repeated
// addition, so no points are lost to accumulated rounding errors, and the
// last point is exactly To when the range divides evenly.
//
// Sample returns an error only if r is invalid. Errors at individual points
// are reported in [Point.Err], so that a single undefined point (such as
// x = 0 in 1/x) does not discard the rest of a graph.
func (e *Expr) Sample(r Range, vars Vars) ([]Point, error) {
	n, err := r.count()
	if err != nil {
		return nil, err
	}
	env := maps.Clone(vars)
	if env == nil {
		env = Vars{}
	}
	points := make([]Point, n)
	for i := range n {
		x := r.From + float64(i)*r.Step
		if i == n-1 && math.Abs(x-r.To) <= 1e-9*math.Abs(r.Step) {
			x = r.To
		}
		env[r.Var] = x
		y, err := e.Eval(env)
		if err != nil {
			y = math.NaN()
		}
		points[i] = Point{X: x, Y: y, Err: err}
	}
	return points, nil
}

// Sample compiles expr and calls [Expr.Sample] with no further variables.
func (p *Parser) Sample(expr string, r Range) ([]Point, error) {
	e, err := p.Compile(expr)
	if err != nil {
		return nil, err
	}
	return e.Sample(r, nil)
}

// count validates r and returns the number of points it describes.
func (r Range) count() (int, error) {
	if !isIdentifier(r.Var) {
		return 0, newError(ErrInvalidArgument, 0, "invalid variable name %q", r.Var)
	}
	if !isFinite(r.From) || !isFinite(r.To) || !isFinite(r.Step) {
		return 0, newError(ErrInvalidArgument, 0, "range bounds and step must be finite numbers")
	}
	if r.From == r.To {
		return 1, nil
	}
	if r.Step == 0 {
		return 0, newError(ErrInvalidArgument, 0, "step must not be zero")
	}
	q := (r.To - r.From) / r.Step
	if q < 0 {
		return 0, newError(ErrInvalidArgument, 0, "step %s points away from %s towards %s",
			formatFloat(r.Step), formatFloat(r.From), formatFloat(r.To))
	}
	// The tolerance keeps the end point when (To-From)/Step is a whole
	// number that came out as 2.9999999999999996 due to rounding.
	q = math.Floor(q + 1e-9)
	if q >= MaxSamplePoints {
		return 0, newError(ErrInvalidArgument, 0, "range has more than %d points", MaxSamplePoints)
	}
	return int(q) + 1, nil
}
