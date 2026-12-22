package request

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type HttpError struct {
	StatusCode int    `json:"statusCode"`
	Body       string `json:"body"`
}

func (he HttpError) Error() string {
	return fmt.Sprintf("http status code: %d, body: %s", he.StatusCode, he.Body)
}

type BasicAuth struct {
	Username string
	Password string
}

type Config struct {
	Method      string
	URL         string
	Body        io.Reader
	QueryParams url.Values
	Headers     http.Header
	BasicAuth   *BasicAuth
	Timeout     time.Duration
}

var client = &http.Client{}

func Send[Out any](ctx context.Context, cfg Config) (Out, error) {
	var out Out

	if cfg.Timeout <= 0 || cfg.Timeout > time.Second*10 {
		cfg.Timeout = time.Second * 5
	}

	ctxWithTimeout, cancelFunc := context.WithTimeout(ctx, cfg.Timeout)

	defer cancelFunc()

	queryParams := ""

	if cfg.QueryParams != nil && len(cfg.QueryParams) > 0 {
		queryParams = "?" + cfg.QueryParams.Encode()
	}

	req, err := http.NewRequestWithContext(ctxWithTimeout, cfg.Method, cfg.URL+queryParams, cfg.Body)

	if err != nil {
		return out, err
	}

	if cfg.BasicAuth != nil {
		req.SetBasicAuth(cfg.BasicAuth.Username, cfg.BasicAuth.Password)
	}

	for h, hv := range cfg.Headers {
		req.Header.Set(h, hv[0])
	}

	resp, err := client.Do(req)

	if err != nil {
		return out, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return out, fmt.Errorf("send failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return out, HttpError{
			StatusCode: resp.StatusCode,
			Body:       string(body),
		}
	}

	if len(body) > 0 {
		err = json.Unmarshal(body, &out)

		if err != nil {
			return out, fmt.Errorf("send failed to unmarshal response: %w", err)
		}
	}

	return out, nil
}
