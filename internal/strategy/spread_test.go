package strategy

import (
	"math"
	"testing"

	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func TestSpreadChange(t *testing.T) {
	tests := []struct {
		name        string
		a, b        marketdata.ClosePair
		alpha, beta float64
		want        float64
	}{
		{
			name:  "simple spread change",
			a:     marketdata.ClosePair{Base: 100, Hedge: 50},
			b:     marketdata.ClosePair{Base: 110, Hedge: 55},
			alpha: 0,
			beta:  1,
			want:  5,
		},
		{
			name:  "with beta coefficient",
			a:     marketdata.ClosePair{Base: 100, Hedge: 50},
			b:     marketdata.ClosePair{Base: 110, Hedge: 55},
			alpha: 0,
			beta:  2,
			want:  0,
		},
		{
			name:  "with alpha and beta",
			a:     marketdata.ClosePair{Base: 100, Hedge: 50},
			b:     marketdata.ClosePair{Base: 110, Hedge: 55},
			alpha: 10,
			beta:  2,
			want:  0,
		},
		{
			name:  "diverging prices",
			a:     marketdata.ClosePair{Base: 100, Hedge: 50},
			b:     marketdata.ClosePair{Base: 120, Hedge: 50},
			alpha: 0,
			beta:  1,
			want:  20,
		},
		{
			name:  "converging prices",
			a:     marketdata.ClosePair{Base: 100, Hedge: 40},
			b:     marketdata.ClosePair{Base: 100, Hedge: 50},
			alpha: 0,
			beta:  1,
			want:  -10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := spreadChange(tt.a, tt.b, tt.alpha, tt.beta)
			if math.Abs(got-tt.want) > 1e-10 {
				t.Errorf("spreadChange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSpreadChange_Properties(t *testing.T) {
	t.Run("inverse relationship", func(t *testing.T) {
		a := marketdata.ClosePair{Base: 100, Hedge: 50}
		b := marketdata.ClosePair{Base: 110, Hedge: 55}
		alpha, beta := 0.0, 1.0

		forward := spreadChange(a, b, alpha, beta)
		backward := spreadChange(b, a, alpha, beta)

		if math.Abs(forward+backward) > 1e-10 {
			t.Errorf("forward + backward = %v, want 0", forward+backward)
		}
	})

	t.Run("zero change for identical pairs", func(t *testing.T) {
		pair := marketdata.ClosePair{Base: 100, Hedge: 50}
		alpha, beta := 0.0, 1.0

		got := spreadChange(pair, pair, alpha, beta)
		if math.Abs(got) > 1e-10 {
			t.Errorf("spreadChange() = %v, want 0", got)
		}
	})

	t.Run("linearity with respect to prices", func(t *testing.T) {
		a := marketdata.ClosePair{Base: 100, Hedge: 50}
		b := marketdata.ClosePair{Base: 110, Hedge: 55}
		alpha, beta := 0.0, 1.0

		normal := spreadChange(a, b, alpha, beta)

		a2 := marketdata.ClosePair{Base: 2 * a.Base, Hedge: 2 * a.Hedge}
		b2 := marketdata.ClosePair{Base: 2 * b.Base, Hedge: 2 * b.Hedge}
		doubled := spreadChange(a2, b2, alpha, beta)

		if math.Abs(doubled-2*normal) > 1e-10 {
			t.Errorf("doubled prices = %v, want %v", doubled, 2*normal)
		}
	})
}
