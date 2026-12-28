package ipsum

import (
	"errors"
	"math"
	"testing"
	"time"
)

// TestPHPRegressions pins down the bugs of the original PHP implementation
// (https://github.com/breskos/ipsum) so that they cannot come back. Each case
// documents what the PHP code did.
func TestPHPRegressions(t *testing.T) {
	values := []struct {
		name, expr string
		want       float64
		php        string
	}{
		{"subtraction is left-associative", "1-2+3", 2, "-4: parsed as 1-(2+3) (E -> T - E)"},
		{"chained subtraction", "10-5-3", 2, "8: parsed as 10-(5-3)"},
		{"division is left-associative", "8/4/2", 1, "4: parsed as 8/(4/2) (T -> F / T)"},
		{"mixed term", "2/4*2", 1, "0.25: parsed as 2/(4*2)"},
		{"unary minus before parenthesis in term", "2*-(3)", -6, "-3: the minus was silently re-applied later"},
		{"unary minus before function in term", "2*-sqrt(4)", -4, "-2"},
		{"tab is whitespace", "1\t+\t2", 3, "1: '\\t' in single quotes is not a tab, rest ignored"},
		{"negative number with decimal comma", "-1,5", -1.5, "-1: comma only handled for positive numbers"},
		{"whitespace before function parenthesis", "sin (0)", 0, "error: function \"sin \" does not exist"},
	}
	for _, tt := range values {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Eval(tt.expr)
			if err != nil {
				t.Fatalf("Eval(%q) error: %v", tt.expr, err)
			}
			if !approxEqual(got, tt.want) {
				t.Errorf("Eval(%q) = %v, want %v (PHP returned %s)", tt.expr, got, tt.want, tt.php)
			}
		})
	}

	errs := []struct {
		name, expr string
		kind       error
		php        string
	}{
		{"trailing tokens", "2 3", ErrSyntax, "2: everything after the first value was ignored"},
		{"implicit multiplication", "2(3)", ErrSyntax, "2"},
		{"unknown characters", "1 + 2 $ 3", ErrSyntax, "3: unknown token ended the parse silently"},
		{"empty parentheses", "()", ErrSyntax, "0"},
		{"reversed parentheses", ")(", ErrSyntax, "0: only the bracket count was checked"},
		{"several decimal points", "1.2.3", ErrSyntax, "1.2: floatval() stopped at the second dot"},
		{"function without parentheses", "sin 1", ErrSyntax, "endless loop searching for '('"},
		{"identifier without parentheses", "foo", ErrUnknownVariable, "endless loop searching for '('"},
	}
	for _, tt := range errs {
		t.Run(tt.name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() {
				_, err := Eval(tt.expr)
				done <- err
			}()
			select {
			case err := <-done:
				if !errors.Is(err, tt.kind) {
					t.Errorf("Eval(%q) error = %v, want %v (PHP returned %s)", tt.expr, err, tt.kind, tt.php)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("Eval(%q) did not terminate (PHP: %s)", tt.expr, tt.php)
			}
		})
	}
}

// The PHP symbol table was a static array shared by all parsers, so a
// function added to one parser was visible to every other parser.
func TestPHPRegressionFunctionTableIsPerParser(t *testing.T) {
	a, b := New(), New()
	if err := a.AddFunction("div2", func(x float64) float64 { return x / 2 }); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Eval("div2(4)", nil); !errors.Is(err, ErrUnknownFunction) {
		t.Errorf("function leaked between parsers: err = %v", err)
	}
}

// The PHP Calculator replaced the variable name in the source text. With the
// default variable name "x", "exp(x)" became "e0p(0)". Variables are now
// bound by name and never touch other identifiers.
func TestPHPRegressionVariableInsideIdentifier(t *testing.T) {
	pts, err := New().Sample("exp(x)", Range{Var: "x", From: 0, To: 1, Step: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, pt := range pts {
		if pt.Err != nil || !approxEqual(pt.Y, math.Exp(pt.X)) {
			t.Errorf("exp(%v) = %v, %v", pt.X, pt.Y, pt.Err)
		}
	}
}

// The PHP Calculator printed the variable with strval(), which produced
// scientific notation such as "-1.3877787807814E-16" near zero. The lexer
// stopped at the "E", so sin() was computed for -1.38 instead of ~0.
func TestPHPRegressionScientificNotationNearZero(t *testing.T) {
	pts, err := New().Sample("sin({x})", Range{Var: "x", From: -1, To: 1, Step: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	for _, pt := range pts {
		if pt.Err != nil || math.Abs(pt.Y-math.Sin(pt.X)) > 1e-12 {
			t.Errorf("sin(%v) = %v, %v", pt.X, pt.Y, pt.Err)
		}
	}
	// Scientific notation is also accepted in formulas.
	if v, err := Eval("sin(-1.3877787807814E-16)"); err != nil || math.Abs(v) > 1e-15 {
		t.Errorf("sin(-1.38E-16) = %v, %v", v, err)
	}
}

// The PHP Calculator added the step repeatedly, so 0.1+0.1+0.1 became
// 0.30000000000000004 > 0.3 and the last point was dropped.
func TestPHPRegressionLastSampleNotLost(t *testing.T) {
	pts, err := New().Sample("x", Range{Var: "x", From: 0, To: 0.3, Step: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 4 || pts[3].X != 0.3 {
		t.Errorf("got %v, want 4 points ending at exactly 0.3", pts)
	}
}

// A step of zero or a negative step made the PHP Calculator loop forever.
func TestPHPRegressionInvalidStep(t *testing.T) {
	for _, r := range []Range{
		{Var: "x", From: 0, To: 1, Step: 0},
		{Var: "x", From: 0, To: 1, Step: -1},
	} {
		if _, err := New().Sample("x", r); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("Sample(%+v) error = %v, want ErrInvalidArgument", r, err)
		}
	}
}

// Errors called exit() in PHP and terminated the whole program; a division
// by zero inside a series of calculations aborted all of them.
func TestPHPRegressionErrorsDoNotAbortSampling(t *testing.T) {
	pts, err := New().Sample("1/x", Range{Var: "x", From: -1, To: 1, Step: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 3 {
		t.Fatalf("got %d points, want 3", len(pts))
	}
	if pts[0].Y != -1 || pts[2].Y != 1 {
		t.Errorf("got %v", pts)
	}
	if !errors.Is(pts[1].Err, ErrDivisionByZero) || !math.IsNaN(pts[1].Y) {
		t.Errorf("point at x=0 = %+v, want NaN with ErrDivisionByZero", pts[1])
	}
}
