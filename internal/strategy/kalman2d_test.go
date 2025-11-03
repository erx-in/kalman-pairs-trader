package strategy

import (
	"math"
	"testing"
)

func TestK2_Update(t *testing.T) {
	tests := []struct {
		name         string
		initAlpha    float64
		initBeta     float64
		initP        float64
		q            float64
		r            float64
		observations [][2]float64
		wantAlpha    float64
		wantBeta     float64
		epsilon      float64
	}{
		{
			name:      "adapting to change",
			initAlpha: 0.0,
			initBeta:  1.0,
			initP:     10.0,
			q:         1.0,
			r:         0.1,
			observations: [][2]float64{
				{1.0, 1.0},
				{2.0, 2.0},
				{3.0, 8.0},
				{4.0, 10.0},
				{5.0, 12.0},
				{6.0, 14.0},
				{7.0, 16.0},
				{8.0, 18.0},
				{9.0, 20.0},
			},
			wantAlpha: 2.0,
			wantBeta:  2.0,
			epsilon:   0.8,
		},
		{
			name:      "stable with noise",
			initAlpha: 1.0,
			initBeta:  1.0,
			initP:     1.0,
			q:         0.001,
			r:         1.0,
			observations: [][2]float64{
				{1.0, 2.2},
				{2.0, 2.8},
				{3.0, 4.3},
				{4.0, 4.7},
				{5.0, 6.1},
			},
			wantAlpha: 1.0,
			wantBeta:  1.0,
			epsilon:   0.2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := NewK2(tt.initAlpha, tt.initBeta, tt.initP, tt.q, tt.r)

			for _, obs := range tt.observations {
				k.Update(obs[0], obs[1])
			}

			alpha, beta := k.GetParams()
			if math.Abs(alpha-tt.wantAlpha) > tt.epsilon {
				t.Errorf("K2.Update() final alpha = %v, want %v ±%v", alpha, tt.wantAlpha, tt.epsilon)
			}
			if math.Abs(beta-tt.wantBeta) > tt.epsilon {
				t.Errorf("K2.Update() final beta = %v, want %v ±%v", beta, tt.wantBeta, tt.epsilon)
			}
		})
	}
}

func TestK2_Properties(t *testing.T) {
	t.Run("zero process noise", func(t *testing.T) {
		k := NewK2(1.0, 1.0, 1.0, 0.0, 1.0)
		initialAlpha := k.Alpha
		initialBeta := k.Beta

		for i := 0; i < 10; i++ {
			prevP00 := k.P00
			prevP11 := k.P11
			k.Update(float64(i), float64(i+1))

			if k.P00 > prevP00 || k.P11 > prevP11 {
				t.Errorf("Iteration %d: uncertainty increased with zero process noise", i)
			}
		}

		alpha, beta := k.GetParams()
		if math.Abs(alpha-initialAlpha) > 1e-6 || math.Abs(beta-initialBeta) > 1e-6 {
			t.Errorf("Parameters changed significantly with perfect observations: (%v,%v) to (%v,%v)",
				initialAlpha, initialBeta, alpha, beta)
		}
	})

	t.Run("high measurement noise", func(t *testing.T) {
		k := NewK2(0.0, 1.0, 1.0, 0.01, 1000.0)
		initialAlpha := k.Alpha
		initialBeta := k.Beta

		for i := 0; i < 5; i++ {
			k.Update(float64(i), float64(2*i+2))
		}

		alpha, beta := k.GetParams()
		if math.Abs(alpha-initialAlpha) > 0.5 || math.Abs(beta-initialBeta) > 0.5 {
			t.Errorf("Parameters changed too quickly with high measurement noise: (%v,%v) to (%v,%v)",
				initialAlpha, initialBeta, alpha, beta)
		}
	})

	t.Run("high process noise", func(t *testing.T) {
		k := NewK2(1.0, 1.0, 1.0, 10.0, 0.1)
		var alphas, betas []float64

		for i := 0; i < 5; i++ {
			k.Update(float64(i), 2.0*float64(i)+float64(i%2))
			alpha, beta := k.GetParams()
			alphas = append(alphas, alpha)
			betas = append(betas, beta)
		}

		var changes int
		for i := 1; i < len(alphas); i++ {
			if math.Abs(alphas[i]-alphas[i-1]) > 0.2 || math.Abs(betas[i]-betas[i-1]) > 0.2 {
				changes++
			}
		}

		if changes < 2 {
			t.Errorf("Expected volatile predictions with high process noise, but got stable sequences: alphas=%v, betas=%v",
				alphas, betas)
		}
	})

	t.Run("covariance coupling", func(t *testing.T) {
		k := NewK2(0.0, 0.0, 1.0, 0.01, 0.1)

		for i := 0; i < 5; i++ {
			x := float64(i)
			y := 2.0*x + 1.0 + 0.1*float64(i%2)
			k.Update(x, y)
		}

		alpha, beta := k.GetParams()
		if math.Abs(alpha-1.0) > 0.3 || math.Abs(beta-2.0) > 0.3 {
			t.Errorf("Failed to learn correlated parameters: got (α=%v, β=%v), want (α≈1, β≈2)",
				alpha, beta)
		}
	})
}
