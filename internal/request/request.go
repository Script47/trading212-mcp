package request

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type BasicAuth struct {
	Username string
	Password string
}

type Config struct {
	Method    string
	URL       string
	Body      io.Reader
	Headers   http.Header
	BasicAuth *BasicAuth
}

type HttpError struct {
	StatusCode int    `json:"statusCode"`
	Body       string `json:"body"`
}

func (he HttpError) Error() string {
	return he.Body
}

func Send[Out any](ctx context.Context, cfg Config) (Out, error) {
	var out Out

	client := &http.Client{Timeout: time.Second * 5}
	req, err := http.NewRequestWithContext(ctx, cfg.Method, cfg.URL, cfg.Body)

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
		return out, fmt.Errorf("failed to read response body: %w", err)
	}

	log.Println(string(body))

	if resp.StatusCode != http.StatusOK {
		return out, HttpError{
			StatusCode: resp.StatusCode,
			Body:       string(body),
		}
	}

	err = json.Unmarshal(body, &out)

	if err != nil {
		return out, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return out, nil
}
