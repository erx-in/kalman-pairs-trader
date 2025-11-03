package strategy

import "math"

func CalculateKellyPosition(z float64, kellyFrac float64, maxPos float64) float64 {
	p := 1.0 / (1.0 + math.Exp(-z))

	f := (2*p - 1) * kellyFrac

	if f < 0 {
		f = -f
	}

	if f > maxPos {
		f = maxPos
	}

	return f
}
