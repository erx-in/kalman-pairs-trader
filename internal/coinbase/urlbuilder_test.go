package coinbase

import (
	"testing"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func TestBuildCandleURL(t *testing.T) {
	cfg := config.Config{
		Host: "api.coinbase.com",
	}
	tests := []struct {
		name        string
		product     string
		startUnix   int64
		endUnix     int64
		granularity marketdata.Granularity
		wantPath    string
		wantQuery   string
	}{
		{
			name:        "valid parameters",
			product:     "BTC-USD",
			startUnix:   1600000000,
			endUnix:     1600001000,
			granularity: marketdata.GranOneMinute,
			wantPath:    "/api/v3/brokerage/products/BTC-USD/candles",
			wantQuery:   "end=1600001000&granularity=ONE_MINUTE&start=1600000000",
		},
		{
			name:        "product with special characters",
			product:     "ETH-USDT",
			startUnix:   1600000000,
			endUnix:     1600001000,
			granularity: marketdata.GranOneHour,
			wantPath:    "/api/v3/brokerage/products/ETH-USDT/candles",
			wantQuery:   "end=1600001000&granularity=ONE_HOUR&start=1600000000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Unix(tt.startUnix, 0).UTC()
			end := time.Unix(tt.endUnix, 0).UTC()
			url := BuildCandleURL(cfg, tt.product, start, end, tt.granularity)

			if url.Path != tt.wantPath {
				t.Errorf("buildCandleURL() path = %v, want %v", url.Path, tt.wantPath)
			}
			if url.RawQuery != tt.wantQuery {
				t.Errorf("buildCandleURL() query = %v, want %v", url.RawQuery, tt.wantQuery)
			}
		})
	}
}
