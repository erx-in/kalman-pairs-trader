package strategy

import "github.com/erx-in/kalman-pairs-trader/internal/marketdata"

func spreadChange(a, b marketdata.ClosePair, alpha, beta float64) float64 {
	sa := a.Base - (alpha + beta*a.Hedge)
	sb := b.Base - (alpha + beta*b.Hedge)
	return sb - sa
}
