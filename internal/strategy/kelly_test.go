package strategy

import (
	"math"
	"testing"
)

type kellyTestCase struct {
	name        string
	description string
	z           float64
	cap         float64
	max         float64
	want        float64
	epsilon     float64
}

var defaultKellyTests = []kellyTestCase{
	{
		name:        "zero z-score",
		description: "Should give zero position at neutral z-score",
		z:           0,
		cap:         1.0,
		max:         1.0,
		want:        0.0,
		epsilon:     1e-10,
	},
	{
		name:        "positive z-score",
		description: "Standard positive deviation case",
		z:           2.0,
		cap:         1.0,
		max:         1.0,
		want:        0.7615941559557649,
		epsilon:     1e-10,
	},
	{
		name:        "negative z-score",
		description: "Should match positive case due to absolute value",
		z:           -2.0,
		cap:         1.0,
		max:         1.0,
		want:        0.7615941559557649,
		epsilon:     1e-10,
	},
	{
		name:        "large z-score",
		description: "Should approach but not exceed maxPos for large deviations",
		z:           10.0,
		cap:         1.0,
		max:         1.0,
		want:        0.9999092042625951,
		epsilon:     1e-5,
	},
	{
		name:        "kelly fraction scaling",
		description: "KellyFrac=0.5 should scale the position size by half",
		z:           2.0,
		cap:         0.5,
		max:         1.0,
		want:        0.3807970779778824,
		epsilon:     1e-10,
	},
	{
		name:        "absolute max position limiting",
		description: "MaxPos should provide hard limit regardless of KellyFrac",
		z:           5.0,
		cap:         1.0,
		max:         0.2,
		want:        0.2,
		epsilon:     1e-10,
	},
	{
		name:        "kelly fraction and max position interaction",
		description: "KellyFrac scaling should still respect MaxPos limit",
		z:           5.0,
		cap:         0.8,
		max:         0.3,
		want:        0.3,
		epsilon:     1e-10,
	},
	{
		name:        "small z-score scaling",
		description: "Small deviations should be proportionally scaled by KellyFrac",
		z:           0.1,
		cap:         0.5,
		max:         1.0,
		want:        0.024979187478940013,
		epsilon:     1e-10,
	},
	{
		name:        "aggressive scaling limited",
		description: "High KellyFrac should still respect MaxPos",
		z:           2.0,
		cap:         2.0,
		max:         0.5,
		want:        0.5,
		epsilon:     1e-10,
	},
}

func TestKelly(t *testing.T) {
	for _, tt := range defaultKellyTests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateKellyPosition(tt.z, tt.cap, tt.max)
			if math.Abs(got-tt.want) > tt.epsilon {
				t.Errorf("CalculateKellyPosition(%v, %v, %v) = %v, want %v (diff: %v)\nDescription: %s",
					tt.z, tt.cap, tt.max, got, tt.want, math.Abs(got-tt.want), tt.description)
			}
		})
	}
}

func TestKelly_Properties(t *testing.T) {
	t.Run("monotonicity", func(t *testing.T) {
		kellyFrac, maxPos := 1.0, 1.0
		var prev float64

		for z := 0.0; z <= 5.0; z += 0.1 {
			current := CalculateKellyPosition(z, kellyFrac, maxPos)
			if z > 0 && current < prev {
				t.Errorf("CalculateKellyPosition not monotonic for z=%v: %v < %v", z, current, prev)
			}
			prev = current
		}
	})

	t.Run("symmetry", func(t *testing.T) {
		zScores := []float64{0.5, 1.0, 2.0, 3.0, 4.0, 5.0}
		kellyFrac, maxPos := 1.0, 1.0
		epsilon := 1e-10

		for _, z := range zScores {
			pos := CalculateKellyPosition(z, kellyFrac, maxPos)
			neg := CalculateKellyPosition(-z, kellyFrac, maxPos)
			if math.Abs(pos-neg) > epsilon {
				t.Errorf("CalculateKellyPosition not symmetric for z=%v: pos=%v, neg=%v", z, pos, neg)
			}
		}
	})

	t.Run("position scaling and limits", func(t *testing.T) {
		cases := []struct {
			kellyFrac float64
			maxPos    float64
		}{
			{0.1, 1.0},
			{0.2, 0.5},
			{0.5, 0.3},
			{2.0, 0.1},
		}

		for _, c := range cases {
			for z := -10.0; z <= 10.0; z += 0.5 {
				got := CalculateKellyPosition(z, c.kellyFrac, c.maxPos)

				if got > c.maxPos {
					t.Errorf("Position size %v exceeds MaxPos %v for z=%v", got, c.maxPos, z)
				}

				if c.kellyFrac < 1.0 {
					baseKelly := CalculateKellyPosition(z, 1.0, math.MaxFloat64)
					if got > baseKelly {
						t.Errorf("Scaled position %v larger than base Kelly %v for z=%v, kellyFrac=%v",
							got, baseKelly, z, c.kellyFrac)
					}
				}
			}
		}
	})
}
