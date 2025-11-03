package marketdata

type ClosePair struct {
	T     int64
	Base  float64
	Hedge float64
}

func GetClosePairs(base, hedge []Candle) []ClosePair {
	i, j := 0, 0
	out := make([]ClosePair, 0, min(len(base), len(hedge)))
	for i < len(base) && j < len(hedge) {
		tb, th := base[i].Start, hedge[j].Start
		if tb == th {
			out = append(out, ClosePair{T: tb, Base: base[i].Close, Hedge: hedge[j].Close})
			i++
			j++
		} else if tb < th {
			i++
		} else {
			j++
		}
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
