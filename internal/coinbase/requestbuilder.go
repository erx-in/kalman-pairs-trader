package coinbase

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
)

func CreateRequest(cfg config.Config, u url.URL) (*http.Request, error) {
	const method = "GET"
	bearer, err := CreateBearer(cfg.Auth.KeyName, cfg.Auth.KeySecret, method, cfg.Host, u.Path)
	if err != nil {
		return nil, fmt.Errorf("creating bearer token: %w", err)
	}

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/json")

	return req, nil
}
