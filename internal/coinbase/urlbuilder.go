package coinbase

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func BuildCandleURL(cfg config.Config, product string, start, end time.Time, granularity marketdata.Granularity) url.URL {
	path := fmt.Sprintf("/api/v3/brokerage/products/%s/candles", product)
	u := url.URL{
		Scheme: "https",
		Host:   cfg.Host,
		Path:   path,
	}

	q := u.Query()
	q.Set("start", strconv.FormatInt(start.Unix(), 10))
	q.Set("end", strconv.FormatInt(end.Unix(), 10))
	q.Set("granularity", granularity.String())
	u.RawQuery = q.Encode()

	return u
}
