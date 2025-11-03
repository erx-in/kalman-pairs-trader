package strategy

type K1 struct{ Beta, P, Q, R float64 }

func NewK1(initBeta, p, q, r float64) *K1 { return &K1{Beta: initBeta, P: p, Q: q, R: r} }

func (k *K1) Update(x, y float64) {
	k.P += k.Q
	v := y - k.Beta*x
	s := k.P*x*x + k.R
	if s == 0 {
		return
	}
	kx := k.P * x / s
	k.Beta += kx * v
	k.P = (1 - kx*x) * k.P
}

func (k *K1) GetParams() (alpha, beta float64) {
	return 0, k.Beta
}
