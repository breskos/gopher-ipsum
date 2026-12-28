package ipsum

import (
	"errors"
	"testing"
)

// FuzzEval checks that arbitrary input never panics or hangs and that every
// failure is reported as an *Error.
func FuzzEval(f *testing.F) {
	for _, s := range []string{
		"sin(4)+cos(4)", "1-2+3", "8/4/2", "2*-(3)", "-1,5", "1e-3", ".5",
		"{x}*pi", "sqrt(-1)", "1/0", "((1))", ")(", "1.2.3", "sin 4", "",
	} {
		f.Add(s)
	}
	p := New()
	f.Fuzz(func(t *testing.T, s string) {
		e, err := p.Compile(s)
		if err != nil {
			var ie *Error
			if !errors.As(err, &ie) {
				t.Fatalf("Compile(%q) returned %T, want *Error", s, err)
			}
			return
		}
		if _, err := e.Eval(Vars{"x": 1.5}); err != nil {
			var ie *Error
			if !errors.As(err, &ie) {
				t.Fatalf("Eval(%q) returned %T, want *Error", s, err)
			}
		}
	})
}

func BenchmarkCompile(b *testing.B) {
	p := New()
	for range b.N {
		if _, err := p.Compile("sin(x)*sin(x) + cos(x)*cos(x) - 2*x/3"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEval(b *testing.B) {
	e := New().MustCompile("sin(x)*sin(x) + cos(x)*cos(x) - 2*x/3")
	vars := Vars{"x": 1.5}
	b.ResetTimer()
	for range b.N {
		if _, err := e.Eval(vars); err != nil {
			b.Fatal(err)
		}
	}
}
