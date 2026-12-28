package ipsum

import (
	"errors"
	"math"
	"testing"
)

func TestSample(t *testing.T) {
	tests := []struct {
		r    Range
		want []float64 // expected X values
	}{
		{Range{Var: "x", From: 0, To: 2, Step: 0.5}, []float64{0, 0.5, 1, 1.5, 2}},
		{Range{Var: "x", From: 0, To: 1, Step: 0.3}, []float64{0, 0.3, 0.6, 0.9}},
		{Range{Var: "x", From: 2, To: 0, Step: -1}, []float64{2, 1, 0}},
		{Range{Var: "x", From: 5, To: 5, Step: 0}, []float64{5}},
		{Range{Var: "x", From: 0, To: 1, Step: 2}, []float64{0}},
		{Range{Var: "x", From: 0, To: 1, Step: 0.1}, []float64{0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1}},
	}
	e := New().MustCompile("2*x")
	for _, tt := range tests {
		pts, err := e.Sample(tt.r, nil)
		if err != nil {
			t.Fatalf("Sample(%+v) error: %v", tt.r, err)
		}
		if len(pts) != len(tt.want) {
			t.Fatalf("Sample(%+v) returned %d points, want %d: %v", tt.r, len(pts), len(tt.want), pts)
		}
		for i, pt := range pts {
			if !approxEqual(pt.X, tt.want[i]) || !approxEqual(pt.Y, 2*pt.X) || pt.Err != nil {
				t.Errorf("Sample(%+v)[%d] = %+v, want X=%v", tt.r, i, pt, tt.want[i])
			}
		}
		// When the range divides evenly, the last point must be exactly To.
		if last := pts[len(pts)-1].X; tt.want[len(tt.want)-1] == tt.r.To && last != tt.r.To {
			t.Errorf("Sample(%+v) last X = %v, want exactly %v", tt.r, last, tt.r.To)
		}
	}
}

func TestSampleWithVars(t *testing.T) {
	e := New().MustCompile("a*x")
	vars := Vars{"a": 3, "x": 100}
	pts, err := e.Sample(Range{Var: "x", From: 1, To: 2, Step: 1}, vars)
	if err != nil {
		t.Fatal(err)
	}
	if pts[0].Y != 3 || pts[1].Y != 6 {
		t.Errorf("got %v", pts)
	}
	if vars["x"] != 100 {
		t.Errorf("Sample modified the caller's vars: %v", vars)
	}
}

func TestSampleInvalidRange(t *testing.T) {
	e := New().MustCompile("x")
	for _, r := range []Range{
		{Var: "", From: 0, To: 1, Step: 1},
		{Var: "1x", From: 0, To: 1, Step: 1},
		{Var: "x", From: 0, To: 1, Step: 0},
		{Var: "x", From: 1, To: 0, Step: 1},
		{Var: "x", From: math.NaN(), To: 1, Step: 1},
		{Var: "x", From: 0, To: math.Inf(1), Step: 1},
		{Var: "x", From: 0, To: 1, Step: math.NaN()},
		{Var: "x", From: 0, To: 1e9, Step: 1e-9},
	} {
		if _, err := e.Sample(r, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("Sample(%+v) error = %v, want ErrInvalidArgument", r, err)
		}
	}
	if _, err := New().Sample("1+", Range{Var: "x", From: 0, To: 1, Step: 1}); !errors.Is(err, ErrSyntax) {
		t.Errorf("Parser.Sample with invalid formula: error = %v, want ErrSyntax", err)
	}
}
