package marketdata

type Result struct {
	Equity    []float64
	Trades    []Trade
	Sharpe    float64
	PnL       float64
	MaxDD     float64
	LastAlpha float64
	LastBeta  float64
}
