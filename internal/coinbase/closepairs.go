package coinbase

import (
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func GetClosePairs(
	cfg config.Config,
	base, hedge string,
	start, end time.Time,
	gran marketdata.Granularity,
) ([]marketdata.ClosePair, error) {
	baseCandles, err := GetCandles(cfg, base, start, end, gran)
	if err != nil {
		return nil, err
	}

	hedgeCandles, err := GetCandles(cfg, hedge, start, end, gran)
	if err != nil {
		return nil, err
	}

	closePairs := marketdata.GetClosePairs(baseCandles, hedgeCandles)
	return closePairs, nil
}
