package strategy

import (
	"math"
	"testing"
)

type testCase struct {
	name      string
	values    []float64
	mean      float64
	std       float64
	tolerance float64
}

var defaultTestCases = []testCase{
	{
		name:      "simple sequence",
		values:    []float64{2, 4, 6, 8, 10},
		mean:      6,
		std:       3.1622776601684,
		tolerance: 1e-10,
	},
	{
		name:      "single value",
		values:    []float64{42},
		mean:      42,
		std:       0,
		tolerance: 1e-10,
	},
	{
		name:      "empty sequence",
		values:    []float64{},
		mean:      0,
		std:       0,
		tolerance: 1e-10,
	},
	{
		name:      "sequence with negative numbers",
		values:    []float64{-2, -1, 0, 1, 2},
		mean:      0,
		std:       1.5811388300841898,
		tolerance: 1e-10,
	},
	{
		name:      "sequence with same values",
		values:    []float64{1, 1, 1, 1, 1},
		mean:      1,
		std:       0,
		tolerance: 1e-10,
	},
	{
		name:      "large values",
		values:    []float64{1e6, 1e6 + 1, 1e6 + 2, 1e6 + 3},
		mean:      1e6 + 1.5,
		std:       1.2909944487358056,
		tolerance: 1e-10,
	},
	{
		name:      "NIST example",
		values:    []float64{2.0, 4.0, 4.0, 4.0, 5.0, 5.0, 7.0, 9.0},
		mean:      5.0,
		std:       2.138089935299395,
		tolerance: 1e-10,
	},
}

func TestWelford_Mean(t *testing.T) {
	for _, tt := range defaultTestCases {
		t.Run(tt.name, func(t *testing.T) {
			w := &W{}
			for _, v := range tt.values {
				w.Add(v)
			}

			got := w.Mean()
			if math.Abs(got-tt.mean) > tt.tolerance {
				t.Errorf("Mean() = %v, want %v (diff: %v)",
					got, tt.mean, math.Abs(got-tt.mean))
			}
		})
	}
}

func TestWelford_Std(t *testing.T) {
	for _, tt := range defaultTestCases {
		t.Run(tt.name, func(t *testing.T) {
			w := &W{}
			for _, v := range tt.values {
				w.Add(v)
			}

			got := w.Std()
			if math.Abs(got-tt.std) > tt.tolerance {
				t.Errorf("Std() = %v, want %v (diff: %v)",
					got, tt.std, math.Abs(got-tt.std))
			}
		})
	}
}

func TestWelford_Add(t *testing.T) {
	t.Run("order independence", func(t *testing.T) {
		values := []float64{1, 2, 3, 4, 5}
		w1 := &W{}
		w2 := &W{}

		for _, v := range values {
			w1.Add(v)
		}

		for i := len(values) - 1; i >= 0; i-- {
			w2.Add(values[i])
		}

		tolerance := 1e-10
		if math.Abs(w1.Mean()-w2.Mean()) > tolerance {
			t.Errorf("Mean values differ when adding in different orders: %v != %v", w1.Mean(), w2.Mean())
		}
		if math.Abs(w1.Std()-w2.Std()) > tolerance {
			t.Errorf("Standard deviations differ when adding in different orders: %v != %v", w1.Std(), w2.Std())
		}
	})

	t.Run("NIST example", func(t *testing.T) {
		values := []float64{2.0, 4.0, 4.0, 4.0, 5.0, 5.0, 7.0, 9.0}
		w := &W{}

		for _, v := range values {
			w.Add(v)
		}

		tests := []struct {
			name      string
			got       float64
			want      float64
			tolerance float64
		}{
			{"mean", w.Mean(), 5.0, 1e-10},
			{"std", w.Std(), 2.138089935299395, 1e-10},
		}

		for _, tt := range tests {
			if math.Abs(tt.got-tt.want) > tt.tolerance {
				t.Errorf("%s = %v, want %v (diff: %v)", tt.name, tt.got, tt.want, math.Abs(tt.got-tt.want))
			}
		}
	})
}

func TestWelford_ZeroValue(t *testing.T) {
	var w W

	if got := w.Mean(); got != 0 {
		t.Errorf("Mean() of zero value = %v, want 0", got)
	}

	if got := w.Std(); got != 0 {
		t.Errorf("Std() of zero value = %v, want 0", got)
	}
}
