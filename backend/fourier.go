package main

import (
	"math"
	"math/cmplx"
)

var samples = 10_000
var threshold = 1e-10

type FourierFunction func(t float64) complex128

func thing(t float64) complex128 {
	a := 2 * math.Pi * t
	b := 2 * math.Pi * 3 * t
	c := 2 * math.Pi * 7 * t

	r := math.Cos(a) + 0.3*math.Sin(b) - 0.2*math.Cos(c)
	im := math.Sin(a) - 0.3*math.Cos(b) + 0.2*math.Sin(c)

	return 325 * complex(r, im)
}

func computeCoeff(function FourierFunction, n int) complex128 {
	sum := 0i
	for j := range samples {
		i := float64(j) / float64(samples)
		dt := 1.0 / float64(samples)
		scalar := function(i) * complex(dt, 0)
		theta := math.Pi * -2.0 * float64(n) * i
		sum += scalar * complex(math.Cos(theta), math.Sin(theta))
	}

	if cmplx.Abs(sum) < threshold {
		return 0i
	}

	return sum
}

// computes in BOTH directions!
// first = C0, then C1, then C-1, then C2, then C-2, .....
func computeAllCoefficients(function FourierFunction, upTo int) []complex128 {
	coeffs := make([]complex128, 0, upTo*2+1)
	coeffs = append(coeffs, computeCoeff(function, 0))
	for i := 1; i <= upTo; i++ {
		coeffs = append(coeffs, computeCoeff(function, i))
		coeffs = append(coeffs, computeCoeff(function, -i))
	}

	return coeffs
}
