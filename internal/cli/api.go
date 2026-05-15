package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type APIClient struct {
	baseURL string
	client  *http.Client
}

func NewAPIClient(baseURL string) *APIClient {
	return &APIClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *APIClient) Add(ip string) (*CreateResponse, error) {
	body, err := json.Marshal(CreateRequest{IP: ip})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/dns", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	var res CreateResponse
	if err := c.do(req, http.StatusCreated, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *APIClient) Delete(ip string) (*DeleteResponse, error) {
	req, err := http.NewRequest(http.MethodDelete, c.baseURL+"/dns/"+ip, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	var res DeleteResponse
	if err := c.do(req, http.StatusOK, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *APIClient) Get(ip string) (*GetResponse, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/dns/"+ip, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	var res GetResponse
	if err := c.do(req, http.StatusOK, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *APIClient) List() (*GetAllResponse, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/dns", nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	var res GetAllResponse
	if err := c.do(req, http.StatusOK, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

func (c *APIClient) do(req *http.Request, expectedStatus int, out any) error {
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != expectedStatus {
		return parseAPIError(resp.StatusCode, body)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func parseAPIError(statusCode int, body []byte) error {
	var errResp ErrorResponse

	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != "" {
		return fmt.Errorf("request failed: status=%d error=%s", statusCode, errResp.Error)
	}

	return fmt.Errorf("request failed: status=%d body=%s", statusCode, string(body))
}
