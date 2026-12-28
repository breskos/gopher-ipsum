package ipsum_test

import (
	"errors"
	"fmt"

	ipsum "github.com/breskos/gopher-ipsum"
)

func Example() {
	v, err := ipsum.Eval("sin(4) + cos(4)")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%.10f\n", v)
	// Output: -1.4104461162
}

func ExampleParser_AddFunction() {
	p := ipsum.New()
	if err := p.AddFunction("div2", func(x float64) float64 { return x / 2 }); err != nil {
		panic(err)
	}
	v, err := p.Eval("div2(sqrt(16)) + 1", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output: 3
}

func ExampleParser_Compile() {
	area := ipsum.New().MustCompile("pi * r * r")
	for _, r := range []float64{1, 2} {
		v, _ := area.Eval(ipsum.Vars{"r": r})
		fmt.Printf("r=%v area=%.4f\n", r, v)
	}
	fmt.Println(area.Variables())
	// Output:
	// r=1 area=3.1416
	// r=2 area=12.5664
	// [pi r]
}

func ExampleExpr_Sample() {
	e := ipsum.New().MustCompile("1 / x")
	points, err := e.Sample(ipsum.Range{Var: "x", From: -1, To: 1, Step: 0.5}, nil)
	if err != nil {
		panic(err)
	}
	for _, p := range points {
		if p.Err != nil {
			fmt.Printf("x=%v undefined\n", p.X)
			continue
		}
		fmt.Printf("x=%v y=%v\n", p.X, p.Y)
	}
	// Output:
	// x=-1 y=-1
	// x=-0.5 y=-2
	// x=0 undefined
	// x=0.5 y=2
	// x=1 y=1
}

func ExampleError() {
	_, err := ipsum.Eval("2 * (3 + 4")
	fmt.Println(err)

	var ie *ipsum.Error
	if errors.As(err, &ie) {
		fmt.Println("column:", ie.Pos, "syntax error:", errors.Is(err, ipsum.ErrSyntax))
	}
	// Output:
	// ipsum: syntax error at column 11: expected ')' to close '(' at column 5, found end of formula
	// column: 11 syntax error: true
}
