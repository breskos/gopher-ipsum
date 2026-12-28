package ipsum

import (
	"errors"
	"math"
	"sync"
	"testing"
)

const eps = 1e-12

func approxEqual(a, b float64) bool {
	if a == b {
		return true
	}
	return math.Abs(a-b) <= eps*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func TestEval(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		// numbers
		{"0", 0},
		{"42", 42},
		{"3.25", 3.25},
		{"3,25", 3.25},
		{".5", 0.5},
		{"1e3", 1000},
		{"1E+3", 1000},
		{"2.5e-1", 0.25},
		{"007", 7},

		// operators and precedence
		{"1+2", 3},
		{"1+2*3", 7},
		{"(1+2)*3", 9},
		{"2*3+4*5", 26},
		{"10/4", 2.5},
		{"1-2-3", -4},
		{"1-2+3", 2},
		{"8/4/2", 1},
		{"2*3/4*5", 7.5},
		{"100/10*10", 100},
		{"((((1))))", 1},

		// unary operators
		{"-1", -1},
		{"+1", 1},
		{"--1", 1},
		{"-+-1", 1},
		{"-(2+3)", -5},
		{"2*-3", -6},
		{"2*-(3)", -6},
		{"2--3", 5},
		{"-2*-2", 4},
		{"-sin(0)+1", 1},
		{"2*-sqrt(4)", -4},
		{"-1,5", -1.5},
		{"-1.5", -1.5},

		// whitespace
		{"  1 +\t2\n* 3 ", 7},
		{"sin (0)", 0},
		{"sqrt( 16 )", 4},

		// functions
		{"sin(4)+cos(4)", math.Sin(4) + math.Cos(4)},
		{"sqrt(16)", 4},
		{"sqrt(sqrt(16))", 2},
		{"ln(e)", 1},
		{"log10(1000)", 3},
		{"log2(8)", 3},
		{"exp(0)", 1},
		{"tan(0)", 0},
		{"abs(-3)", 3},
		{"floor(2.7)+ceil(2.2)+round(2.5)", 8},
		{"asin(1)", math.Pi / 2},
		{"acos(1)", 0},
		{"atan(1)*4", math.Pi},
		{"sin(cos(0)-1)", 0},
		{"sqrt((3*3)+(4*4))", 5},
		{"sqrt(4)*sqrt(9)", 6},
		{"sin(1)/cos(1)", math.Tan(1)},

		// constants
		{"pi", math.Pi},
		{"2*pi", 2 * math.Pi},
		{"e", math.E},
		{"cos(pi)", -1},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			got, err := Eval(tt.expr)
			if err != nil {
				t.Fatalf("Eval(%q) error: %v", tt.expr, err)
			}
			if !approxEqual(got, tt.want) {
				t.Errorf("Eval(%q) = %v, want %v", tt.expr, got, tt.want)
			}
		})
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		expr string
		kind error
		pos  int
	}{
		{"", ErrSyntax, 1},
		{"   ", ErrSyntax, 4},
		{"1+", ErrSyntax, 3},
		{"*1", ErrSyntax, 1},
		{"()", ErrSyntax, 2},
		{")(", ErrSyntax, 1},
		{"(1+2", ErrSyntax, 5},
		{"1+2)", ErrSyntax, 4},
		{"2 3", ErrSyntax, 3},
		{"2(3)", ErrSyntax, 2},
		{"(1)(2)", ErrSyntax, 4},
		{"2x", ErrSyntax, 2},
		{"1.2.3", ErrSyntax, 1},
		{"1,2,3", ErrSyntax, 1},
		{"1.", ErrSyntax, 1},
		{"1.+2", ErrSyntax, 1},
		{"1 $ 2", ErrSyntax, 3},
		{"1 + 2 # comment", ErrSyntax, 7},
		{"sin 4", ErrSyntax, 1},
		{"sin", ErrSyntax, 1},
		{"sin()", ErrSyntax, 5},
		{"sin(1", ErrSyntax, 6},
		{"{x", ErrSyntax, 1},
		{"{}", ErrSyntax, 1},
		{"{1}", ErrSyntax, 1},
		{"sqrt(4)(", ErrSyntax, 8},
		{"foo(1)", ErrUnknownFunction, 1},
		{"SIN(1)", ErrUnknownFunction, 1},
		{"x", ErrUnknownVariable, 1},
		{"1 + {y}", ErrUnknownVariable, 5},
		{"1/0", ErrDivisionByZero, 2},
		{"1/(2-2)", ErrDivisionByZero, 2},
		{"1/-0", ErrDivisionByZero, 2},
		{"0/0", ErrDivisionByZero, 2},
		{"sqrt(-1)", ErrMath, 1},
		{"ln(0)", ErrMath, 1},
		{"log10(-5)", ErrMath, 1},
		{"exp(1000)", ErrMath, 1},
		{"1e308*10", ErrMath, 6},
		{"1e999", ErrMath, 1},
		{"1+ √2", ErrSyntax, 4},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			v, err := Eval(tt.expr)
			if err == nil {
				t.Fatalf("Eval(%q) = %v, want error %v", tt.expr, v, tt.kind)
			}
			if !errors.Is(err, tt.kind) {
				t.Fatalf("Eval(%q) error = %v, want kind %v", tt.expr, err, tt.kind)
			}
			var ie *Error
			if !errors.As(err, &ie) {
				t.Fatalf("Eval(%q) error %T is not *Error", tt.expr, err)
			}
			if ie.Pos != tt.pos {
				t.Errorf("Eval(%q) error position = %d, want %d (%v)", tt.expr, ie.Pos, tt.pos, err)
			}
		})
	}
}

func TestErrorString(t *testing.T) {
	_, err := Eval("1/0")
	if got, want := err.Error(), "ipsum: division by zero at column 2: 1 / 0"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	err = New().AddFunction("1x", math.Abs)
	if got, want := err.Error(), `ipsum: invalid argument: invalid function name "1x"`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestDeepNesting(t *testing.T) {
	deep := func(n int, prefix, suffix string) string {
		s := "1"
		for range n {
			s = prefix + s + suffix
		}
		return s
	}
	if _, err := Eval(deep(MaxDepth, "(", ")")); err != nil {
		t.Errorf("nesting depth %d: unexpected error %v", MaxDepth, err)
	}
	for _, expr := range []string{
		deep(MaxDepth+1, "(", ")"),
		deep(MaxDepth+1, "sin(", ")"),
		deep(MaxDepth+1, "-", ""),
	} {
		if _, err := Eval(expr); !errors.Is(err, ErrSyntax) {
			t.Errorf("nesting depth %d: error = %v, want ErrSyntax", MaxDepth+1, err)
		}
	}
}

func TestAddFunction(t *testing.T) {
	p := New()
	if err := p.AddFunction("div2", func(x float64) float64 { return x / 2 }); err != nil {
		t.Fatal(err)
	}
	got, err := p.Eval("div2(sin(pi/2)) + div2(3)", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !approxEqual(got, 2) {
		t.Errorf("got %v, want 2", got)
	}

	// Overriding a built-in only affects this parser.
	if err := p.AddFunction("sin", func(float64) float64 { return 42 }); err != nil {
		t.Fatal(err)
	}
	if v, _ := p.Eval("sin(0)", nil); v != 42 {
		t.Errorf("overridden sin(0) = %v, want 42", v)
	}
	if v, _ := New().Eval("sin(0)", nil); v != 0 {
		t.Errorf("sin(0) on a fresh parser = %v, want 0", v)
	}
	if _, err := Eval("div2(1)"); !errors.Is(err, ErrUnknownFunction) {
		t.Errorf("div2 leaked into the default parser: err = %v", err)
	}

	for _, name := range []string{"", "1x", "a-b", "a b", "(", "sin("} {
		if err := p.AddFunction(name, math.Abs); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("AddFunction(%q) error = %v, want ErrInvalidArgument", name, err)
		}
	}
	if err := p.AddFunction("nilfn", nil); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("AddFunction with nil func: error = %v, want ErrInvalidArgument", err)
	}
	for _, name := range []string{"f", "_f", "f_2", "log10", "größe"} {
		if err := p.AddFunction(name, math.Abs); err != nil {
			t.Errorf("AddFunction(%q) unexpected error %v", name, err)
		}
	}
}

func TestRemoveFunction(t *testing.T) {
	p := New()
	if !p.RemoveFunction("sin") {
		t.Fatal("RemoveFunction(sin) = false, want true")
	}
	if p.RemoveFunction("sin") {
		t.Fatal("second RemoveFunction(sin) = true, want false")
	}
	if _, err := p.Eval("sin(1)", nil); !errors.Is(err, ErrUnknownFunction) {
		t.Errorf("error = %v, want ErrUnknownFunction", err)
	}
}

func TestFunctions(t *testing.T) {
	got := New().Functions()
	want := []string{"abs", "acos", "asin", "atan", "ceil", "cos", "exp", "floor",
		"ln", "log10", "log2", "round", "sin", "sqrt", "tan"}
	if len(got) != len(want) {
		t.Fatalf("Functions() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Functions() = %v, want %v", got, want)
		}
	}
}

func TestConstantsAndVariables(t *testing.T) {
	p := New()
	if err := p.SetConstant("c", 299792458); err != nil {
		t.Fatal(err)
	}
	if err := p.SetConstant("2c", 1); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("SetConstant(2c) error = %v, want ErrInvalidArgument", err)
	}
	if v, err := p.Eval("c/1000", nil); err != nil || v != 299792.458 {
		t.Errorf("c/1000 = %v, %v", v, err)
	}
	// Variables shadow constants.
	if v, err := p.Eval("pi", Vars{"pi": 3}); err != nil || v != 3 {
		t.Errorf("pi with pi=3 = %v, %v", v, err)
	}
	// Both variable syntaxes refer to the same variable.
	if v, err := p.Eval("x * { x } + {y}", Vars{"x": 3, "y": 1}); err != nil || v != 10 {
		t.Errorf("x*{x}+{y} = %v, %v", v, err)
	}
	consts := p.Constants()
	consts["pi"] = 4 // must not modify the parser
	if v, _ := p.Eval("pi", nil); v != math.Pi {
		t.Errorf("Constants() returned a map that aliases the parser's constants")
	}
}

func TestCompile(t *testing.T) {
	p := New()
	e, err := p.Compile("a*x*x + b*x + {c} + pi")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.String(); got != "a*x*x + b*x + {c} + pi" {
		t.Errorf("String() = %q", got)
	}
	want := []string{"a", "b", "c", "pi", "x"}
	got := e.Variables()
	if len(got) != len(want) {
		t.Fatalf("Variables() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Variables() = %v, want %v", got, want)
		}
	}
	for x := -3.0; x <= 3; x++ {
		v, err := e.Eval(Vars{"a": 1, "b": 2, "c": 3, "x": x})
		if err != nil {
			t.Fatal(err)
		}
		if w := x*x + 2*x + 3 + math.Pi; !approxEqual(v, w) {
			t.Errorf("x=%v: got %v, want %v", x, v, w)
		}
	}
	if _, err := e.Eval(Vars{"a": 1}); !errors.Is(err, ErrUnknownVariable) {
		t.Errorf("missing variables: error = %v, want ErrUnknownVariable", err)
	}

	// A compiled Expr keeps the functions it was compiled with.
	if err := p.AddFunction("f", func(x float64) float64 { return x + 1 }); err != nil {
		t.Fatal(err)
	}
	e2 := p.MustCompile("f(1)")
	p.RemoveFunction("f")
	if v, err := e2.Eval(nil); err != nil || v != 2 {
		t.Errorf("f(1) after RemoveFunction = %v, %v; want 2", v, err)
	}
}

func TestMustCompilePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustCompile did not panic on an invalid formula")
		}
	}()
	New().MustCompile("1+")
}

func TestConcurrentUse(t *testing.T) {
	p := New()
	e := p.MustCompile("sin(x)*sin(x) + cos(x)*cos(x)")
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 200 {
				v, err := e.Eval(Vars{"x": float64(i*j) / 10})
				if err != nil || !approxEqual(v, 1) {
					t.Errorf("got %v, %v", v, err)
					return
				}
				if _, err := p.Eval("abs(-1)", nil); err != nil {
					t.Error(err)
					return
				}
				_ = p.AddFunction("g", math.Abs)
			}
		}()
	}
	wg.Wait()
}
