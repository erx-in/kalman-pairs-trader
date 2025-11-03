package strategy

type K2 struct {
	Alpha, Beta, P00, P01, P10, P11, Q, R float64
}

func NewK2(initAlpha, initBeta, p, q, r float64) *K2 {
	return &K2{
		Alpha: initAlpha,
		Beta:  initBeta,
		P00:   p,
		P11:   p,
		P01:   0,
		P10:   0,
		Q:     q,
		R:     r,
	}
}

func (k *K2) Update(x, y float64) {
	k.P00 += k.Q
	k.P11 += k.Q

	k.P10 = k.P01

	v := y - (k.Alpha + k.Beta*x)

	s := k.P00 + 2*k.P01*x + k.P11*x*x + k.R
	if s <= 0 {
		return
	}

	k0 := (k.P00 + k.P01*x) / s
	k1 := (k.P10 + k.P11*x) / s

	k.Alpha += k0 * v
	k.Beta += k1 * v

	k.P00 = k.P00 - k0*(k.P00+k.P01*x)
	k.P11 = k.P11 - k1*(k.P10+k.P11*x)
	k.P01 = k.P01 - k0*(k.P01+k.P11*x)
	k.P10 = k.P01
}

func (k *K2) GetParams() (alpha, beta float64) {
	return k.Alpha, k.Beta
}
