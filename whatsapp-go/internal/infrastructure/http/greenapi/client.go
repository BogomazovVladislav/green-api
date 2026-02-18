package greenapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type Client struct {
	apiURL string
	client *http.Client
	log    *slog.Logger
}

func NewClient(apiURL string, log *slog.Logger) *Client {
	return &Client{
		apiURL: apiURL,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
		log: log,
	}
}

func (c *Client) buildURL(idInstance, token, method string) string {
	return fmt.Sprintf(
		"%s/waInstance%s/%s/%s",
		c.apiURL,
		idInstance,
		method,
		token,
	)
}

func (c *Client) Get(ctx context.Context, idInstance, token, method string) ([]byte, error) {
	url := c.buildURL(idInstance, token, method)

	c.log.Debug("sending GET request",
		"method", method,
		"idInstance", idInstance,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		c.log.Error("failed to create request", "error", err)
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("request failed", "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.log.Error("failed to read response body", "error", err)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		c.log.Error("green-api returned error", "status", resp.StatusCode, "body", string(body))
		return nil, fmt.Errorf("green-api error: status=%d body=%s", resp.StatusCode, string(body))
	}

	c.log.Info("green-api GET response", "method", method, "status", resp.StatusCode)
	return body, nil
}

func (c *Client) Post(ctx context.Context, idInstance, token, method string, payload map[string]string) ([]byte, error) {
	url := c.buildURL(idInstance, token, method)

	c.log.Debug("sending POST request", "method", method, "idInstance", idInstance)

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		c.log.Error("failed to marshal payload", "error", err)
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		c.log.Error("failed to create request", "error", err)
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("request failed", "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.log.Error("failed to read response body", "error", err)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		c.log.Error("green-api returned error", "status", resp.StatusCode, "body", string(respBody))
		return nil, fmt.Errorf("green-api error: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	c.log.Info("green-api POST response", "method", method, "status", resp.StatusCode)
	return respBody, nil
}
