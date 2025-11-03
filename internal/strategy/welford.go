package strategy

import "math"

type W struct {
	n    float64
	mean float64
	m2   float64
}

func (w *W) Add(x float64) {
	w.n++
	d := x - w.mean
	w.mean += d / w.n
	w.m2 += d * (x - w.mean)
}

func (w *W) Mean() float64 {
	return w.mean
}

func (w *W) Std() float64 {
	if w.n < 2 {
		return 0
	}
	v := w.m2 / (w.n - 1)
	if v <= 0 {
		return 0
	}
	return math.Sqrt(v)
}
