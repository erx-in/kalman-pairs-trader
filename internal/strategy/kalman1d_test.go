package strategy

import (
	"math"
	"testing"
)

func TestK1_Update(t *testing.T) {
	tests := []struct {
		name         string
		initBeta     float64
		initP        float64
		q            float64
		r            float64
		observations [][2]float64
		wantBeta     float64
		epsilon      float64
	}{
		{
			name:     "simple linear relationship",
			initBeta: 1.0,
			initP:    1.0,
			q:        0.01,
			r:        1.0,
			observations: [][2]float64{
				{1.0, 1.0},
				{2.0, 2.0},
				{3.0, 3.0},
			},
			wantBeta: 1.0,
			epsilon:  1e-6,
		},
		{
			name:     "noisy linear relationship",
			initBeta: 0.0,
			initP:    1.0,
			q:        0.01,
			r:        0.1,
			observations: [][2]float64{
				{1.0, 2.1},
				{2.0, 3.9},
				{3.0, 6.2},
				{4.0, 7.8},
				{5.0, 10.1},
			},
			wantBeta: 2.0,
			epsilon:  0.1,
		},
		{
			name:     "adapting to change",
			initBeta: 1.0,
			initP:    1.0,
			q:        0.1,
			r:        0.1,
			observations: [][2]float64{
				{1.0, 1.0},
				{2.0, 2.0},
				{3.0, 6.0},
				{4.0, 8.0},
				{5.0, 10.0},
			},
			wantBeta: 2.0,
			epsilon:  0.2,
		},
		{
			name:     "stable with noise",
			initBeta: 1.0,
			initP:    1.0,
			q:        0.001,
			r:        1.0,
			observations: [][2]float64{
				{1.0, 1.2},
				{2.0, 1.8},
				{3.0, 3.3},
				{4.0, 3.7},
				{5.0, 5.1},
			},
			wantBeta: 1.0,
			epsilon:  0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := NewK1(tt.initBeta, tt.initP, tt.q, tt.r)

			for _, obs := range tt.observations {
				k.Update(obs[0], obs[1])
			}

			_, beta := k.GetParams()
			if math.Abs(beta-tt.wantBeta) > tt.epsilon {
				t.Errorf("K1.Update() final beta = %v, want %v ±%v", beta, tt.wantBeta, tt.epsilon)
			}
		})
	}
}

func TestK1_Properties(t *testing.T) {
	t.Run("zero process noise", func(t *testing.T) {
		k := NewK1(1.0, 1.0, 0.0, 1.0)
		initialBeta := k.Beta

		for i := 0; i < 10; i++ {
			prevP := k.P
			k.Update(float64(i), float64(i))

			if k.P > prevP {
				t.Errorf("Iteration %d: uncertainty increased with zero process noise: %v > %v",
					i, k.P, prevP)
			}
		}

		_, finalBeta := k.GetParams()
		if math.Abs(finalBeta-initialBeta) > 1e-6 {
			t.Errorf("Beta changed significantly with perfect observations: %v to %v",
				initialBeta, finalBeta)
		}
	})

	t.Run("high measurement noise", func(t *testing.T) {
		k := NewK1(1.0, 1.0, 0.01, 1000.0)
		initialBeta := k.Beta

		for i := 0; i < 5; i++ {
			k.Update(float64(i), float64(2*i))
		}

		_, finalBeta := k.GetParams()
		if math.Abs(finalBeta-initialBeta) > 0.5 {
			t.Errorf("Beta changed too quickly with high measurement noise: %v to %v",
				initialBeta, finalBeta)
		}
	})

	t.Run("high process noise", func(t *testing.T) {
		k := NewK1(1.0, 1.0, 1.0, 0.01)
		var predictions []float64

		inputs := [][2]float64{
			{1.0, 1.1},
			{1.0, 0.9},
			{1.0, 1.2},
			{1.0, 0.8},
			{1.0, 1.1},
		}

		for _, input := range inputs {
			k.Update(input[0], input[1])
			_, beta := k.GetParams()
			predictions = append(predictions, beta)
		}

		totalChange := 0.0
		for i := 1; i < len(predictions); i++ {
			totalChange += math.Abs(predictions[i] - predictions[i-1])
		}

		avgChange := totalChange / float64(len(predictions)-1)
		if avgChange < 0.1 {
			t.Errorf("Expected volatile predictions with high process noise, got stable sequence: %v (avg change: %v)",
				predictions, avgChange)
		}
	})
}
