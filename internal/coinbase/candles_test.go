package coinbase

import (
	"testing"

	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func TestParseCandles(t *testing.T) {
	tests := []struct {
		name    string
		input   candlesResp
		want    []marketdata.Candle
		wantErr bool
	}{
		{
			name: "valid candles",
			input: candlesResp{
				Candles: []struct {
					Start  string `json:"start"`
					Low    string `json:"low"`
					High   string `json:"high"`
					Open   string `json:"open"`
					Close  string `json:"close"`
					Volume string `json:"volume"`
				}{
					{
						Start:  "1600000000",
						Low:    "10000.00",
						High:   "11000.00",
						Open:   "10500.00",
						Close:  "10800.00",
						Volume: "1.5",
					},
				},
			},
			want: []marketdata.Candle{
				{
					Start:  1600000000,
					Low:    10000.00,
					High:   11000.00,
					Open:   10500.00,
					Close:  10800.00,
					Volume: 1.5,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid number format",
			input: candlesResp{
				Candles: []struct {
					Start  string `json:"start"`
					Low    string `json:"low"`
					High   string `json:"high"`
					Open   string `json:"open"`
					Close  string `json:"close"`
					Volume string `json:"volume"`
				}{
					{
						Start:  "not-a-number",
						Low:    "10000.00",
						High:   "11000.00",
						Open:   "10500.00",
						Close:  "10800.00",
						Volume: "1.5",
					},
				},
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCandles(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("parseCandles() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("parseCandles() got %v candles, want %v", len(got), len(tt.want))
					return
				}

				for i := range got {
					if got[i] != tt.want[i] {
						t.Errorf("parseCandles()[%d] = %v, want %v", i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}
