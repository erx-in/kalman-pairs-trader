package coinbase

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

type candlesResp struct {
	Candles []struct {
		Start  string `json:"start"`
		Low    string `json:"low"`
		High   string `json:"high"`
		Open   string `json:"open"`
		Close  string `json:"close"`
		Volume string `json:"volume"`
	} `json:"candles"`
}

func parseCandles(cr candlesResp) ([]marketdata.Candle, error) {
	out := make([]marketdata.Candle, 0, len(cr.Candles))

	for _, c := range cr.Candles {
		start, err1 := strconv.ParseInt(c.Start, 10, 64)
		lo, err2 := strconv.ParseFloat(c.Low, 64)
		hi, err3 := strconv.ParseFloat(c.High, 64)
		op, err4 := strconv.ParseFloat(c.Open, 64)
		cl, err5 := strconv.ParseFloat(c.Close, 64)
		vol, err6 := strconv.ParseFloat(c.Volume, 64)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil || err6 != nil {
			return nil, fmt.Errorf("parse candle error: start=%v, low=%v, high=%v, open=%v, close=%v, volume=%v",
				c.Start, c.Low, c.High, c.Open, c.Close, c.Volume)
		}
		out = append(out, marketdata.Candle{
			Start:  start,
			Open:   op,
			High:   hi,
			Low:    lo,
			Close:  cl,
			Volume: vol,
		})
	}
	return out, nil
}

func GetCandles(cfg config.Config, product string, start time.Time, end time.Time, granularity marketdata.Granularity) ([]marketdata.Candle, error) {
	u := BuildCandleURL(cfg, product, start, end, granularity)

	req, err := CreateRequest(cfg, u)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
	}

	var cr candlesResp
	if err := json.Unmarshal(body, &cr); err != nil {
		return nil, fmt.Errorf("unmarshalling response: %w", err)
	}

	return parseCandles(cr)
}
