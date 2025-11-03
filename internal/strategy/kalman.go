package strategy

import "github.com/erx-in/kalman-pairs-trader/internal/config"

type KalmanFilter interface {
	Update(x, y float64)
	GetParams() (alpha, beta float64)
}

func NewKalmanFilter(p config.Args) KalmanFilter {
	if p.Mode == config.K1D {
		return NewK1(p.InitBeta, p.InitVar, p.Q, p.R)
	}
	return NewK2(p.InitAlpha, p.InitBeta, p.InitVar, p.Q, p.R)
}

var (
	_ KalmanFilter = (*K1)(nil)
	_ KalmanFilter = (*K2)(nil)
)
