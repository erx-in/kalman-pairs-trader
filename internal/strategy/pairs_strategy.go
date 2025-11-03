package strategy

import (
	"math"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func SimulateKalmanTrading(p config.Args, pairs []marketdata.ClosePair) marketdata.Result {
	kf := NewKalmanFilter(p)
	w := W{}
	pos := 0.0
	eq := make([]float64, len(pairs))
	trs := make([]marketdata.Trade, 0, 64)
	equity := 0.0
	peak := 0.0
	maxdd := 0.0
	rAccum := 0.0
	r2Accum := 0.0

	var alpha, beta float64

	for i := 1; i < len(pairs); i++ {
		x0, y0 := pairs[i-1].Hedge, pairs[i-1].Base
		kf.Update(x0, y0)
		alpha, beta = kf.GetParams()

		spread := pairs[i].Base - (alpha + beta*pairs[i].Hedge)

		w.Add(spread)

		mu := w.Mean()
		sd := w.Std()

		if sd == 0 {
			eq[i] = equity
			continue
		}

		z := (spread - mu) / sd

		if math.Abs(z) > p.StopZ {
			if pos != 0 {
				trs = append(trs, marketdata.Trade{T: pairs[i].T, Pos: 0, Z: z})
				pos = 0
			}
		} else {
			if pos == 0 {
				if z > p.EntryZ {
					pos = -CalculateKellyPosition(z, p.KellyFracCap, p.MaxPosition)
					trs = append(trs, marketdata.Trade{T: pairs[i].T, Pos: pos, Z: z})
				} else if z < -p.EntryZ {
					pos = +CalculateKellyPosition(z, p.KellyFracCap, p.MaxPosition)
					trs = append(trs, marketdata.Trade{T: pairs[i].T, Pos: pos, Z: z})
				}
			} else if math.Abs(z) < p.ExitZ {
				trs = append(trs, marketdata.Trade{T: pairs[i].T, Pos: 0, Z: z})
				pos = 0
			}
		}

		r := pos * -spreadChange(pairs[i-1], pairs[i], alpha, beta)
		equity += r

		if equity > peak {
			peak = equity
		}

		if d := peak - equity; d > maxdd {
			maxdd = d
		}

		rAccum += r
		r2Accum += r * r
		eq[i] = equity
	}

	sharpe := 0.0
	n := float64(len(pairs) - 1)

	if n > 1 {
		mean := rAccum / n
		varVar := (r2Accum/n - mean*mean)

		if varVar > 0 {
			sharpe = mean / math.Sqrt(varVar)
		}
	}

	return marketdata.Result{Equity: eq, Trades: trs, Sharpe: sharpe, PnL: equity, MaxDD: maxdd, LastAlpha: alpha, LastBeta: beta}
}
