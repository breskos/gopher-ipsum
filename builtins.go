package ipsum

import "math"

// builtinFuncs are registered on every new Parser. The first seven are the
// functions of the original PHP implementation.
var builtinFuncs = map[string]Func{
	"sin":   math.Sin,
	"cos":   math.Cos,
	"tan":   math.Tan,
	"sqrt":  math.Sqrt,
	"ln":    math.Log,
	"log10": math.Log10,
	"exp":   math.Exp,

	"abs":   math.Abs,
	"asin":  math.Asin,
	"acos":  math.Acos,
	"atan":  math.Atan,
	"ceil":  math.Ceil,
	"floor": math.Floor,
	"round": math.Round,
	"log2":  math.Log2,
}

// builtinConsts are defined on every new Parser.
var builtinConsts = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}
