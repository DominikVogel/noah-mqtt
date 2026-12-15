package growatt_app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"noah-mqtt/internal/misc"
	"strings"
)

// errSessionExpired is returned when growatt answers with an HTML page instead of JSON,
// which usually means that the session expired and a new login is required.
var errSessionExpired = errors.New("growatt session expired (received html instead of json)")

// postForm sends the request and retries it according to the client's retry policy.
// If the session expired, it logs in again (once per attempt) before repeating the request.
func (h *Client) postForm(url string, data url.Values, responseBody any) (*http.Response, error) {
	var resp *http.Response
	err := misc.Retry(url, h.retry, func() error {
		var err error
		resp, err = h.postFormOnce(url, data, responseBody)
		if errors.Is(err, errSessionExpired) {
			slog.Info("session expired, logging in again (app)")
			if loginErr := h.Login(); loginErr != nil {
				return fmt.Errorf("could not re-login: %w", loginErr)
			}
			resp, err = h.postFormOnce(url, data, responseBody)
		}
		return err
	})
	return resp, err
}

// postFormNoRelogin sends the request with retries but never triggers a login (used by the login itself).
func (h *Client) postFormNoRelogin(url string, data url.Values, responseBody any) (*http.Response, error) {
	var resp *http.Response
	err := misc.Retry(url, h.retry, func() error {
		var err error
		resp, err = h.postFormOnce(url, data, responseBody)
		return err
	})
	return resp, err
}

func (h *Client) postFormOnce(url string, data url.Values, responseBody any) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if len(h.token) > 0 {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", h.token))
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36")
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("request failed: (HTTP %s) %s", resp.Status, string(b))
	}

	if responseBody != nil {
		if err := json.Unmarshal(b, &responseBody); err != nil {
			if strings.Contains(err.Error(), "invalid character '<' looking for beginning of value") {
				return nil, errSessionExpired
			}
			return nil, err
		}
	}

	return resp, nil
}
