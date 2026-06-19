package panel

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	now        func() int64
}

type SearchResult struct {
	Total int             `json:"total"`
	Items json.RawMessage `json:"items"`
}

type ComposeCreate struct {
	TaskID    string `json:"taskID,omitempty"`
	Name      string `json:"name,omitempty"`
	From      string `json:"from"`
	File      string `json:"file,omitempty"`
	Path      string `json:"path,omitempty"`
	Template  int    `json:"template,omitempty"`
	Env       string `json:"env,omitempty"`
	ForcePull bool   `json:"forcePull"`
}

type ComposeUpdate struct {
	TaskID     string `json:"taskID,omitempty"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	DetailPath string `json:"detailPath,omitempty"`
	Content    string `json:"content"`
	Env        string `json:"env,omitempty"`
	ForcePull  bool   `json:"forcePull"`
}

type ComposeOperation struct {
	Name      string `json:"name"`
	Operation string `json:"operation"`
	Path      string `json:"path,omitempty"`
	WithFile  bool   `json:"withFile"`
	Force     bool   `json:"force"`
}

func NewClient(address, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(address, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		now:        func() int64 { return time.Now().Unix() },
	}
}

func (c *Client) SearchCompose(page, pageSize int, info string) (SearchResult, error) {
	var out SearchResult
	err := c.post("/api/v2/containers/compose/search", map[string]any{
		"page": page, "pageSize": pageSize, "info": info,
	}, &out)
	return out, err
}

func (c *Client) LoadComposeEnv(path string) (json.RawMessage, error) {
	var out json.RawMessage
	err := c.post("/api/v2/containers/compose/env", map[string]string{"path": path}, &out)
	return out, err
}

func (c *Client) TestCompose(req ComposeCreate) (bool, error) {
	var out bool
	err := c.post("/api/v2/containers/compose/test", req, &out)
	return out, err
}

func (c *Client) CreateCompose(req ComposeCreate) error {
	return c.post("/api/v2/containers/compose", req, nil)
}

func (c *Client) UpdateCompose(req ComposeUpdate) error {
	return c.post("/api/v2/containers/compose/update", req, nil)
}

func (c *Client) OperateCompose(req ComposeOperation) error {
	return c.post("/api/v2/containers/compose/operate", req, nil)
}

func (c *Client) post(path string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	timestamp := fmt.Sprintf("%d", c.now())
	req.Header.Set("1Panel-Timestamp", timestamp)
	req.Header.Set("1Panel-Token", authToken(c.apiKey, timestamp))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("request %s failed: http %d: %s", path, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	if envelope.Code != 0 && envelope.Code != 200 {
		return fmt.Errorf("1Panel API error %d: %s", envelope.Code, envelope.Message)
	}
	if out != nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		if raw, ok := out.(*json.RawMessage); ok {
			*raw = envelope.Data
			return nil
		}
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("parse response data: %w", err)
		}
	}
	return nil
}

func authToken(apiKey, timestamp string) string {
	sum := md5.Sum([]byte("1panel" + apiKey + timestamp))
	return hex.EncodeToString(sum[:])
}
