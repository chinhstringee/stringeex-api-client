package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to the StringeeX REST API using a signed JWT.
type Client struct {
	cfg   Config
	token string
	http  *http.Client
}

// NewClient generates the auth token and returns a ready client.
func NewClient(cfg Config) (*Client, error) {
	tok, err := GenerateToken(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{
		cfg:   cfg,
		token: tok,
		http:  &http.Client{Timeout: time.Duration(cfg.TimeoutSec) * time.Second},
	}, nil
}

func (c *Client) buildURL(path string, q url.Values) string {
	u := strings.TrimRight(c.cfg.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

func (c *Client) newRequest(path string, q url.Values) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, c.buildURL(path, q), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Stringee-Auth", c.token)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// GetRaw performs a GET and returns the raw response body.
func (c *Client) GetRaw(path string, q url.Values) ([]byte, error) {
	req, err := c.newRequest(path, q)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return body, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(body), 400))
	}
	return body, nil
}

// Download streams a GET response body to w (recordings / binaries).
func (c *Client) Download(path string, q url.Values, w io.Writer) (int64, string, error) {
	req, err := c.newRequest(path, q)
	if err != nil {
		return 0, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return 0, "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}
	n, err := io.Copy(w, resp.Body)
	return n, resp.Header.Get("Content-Type"), err
}

type envelope struct {
	R    int             `json:"r"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type pageData struct {
	Rows        []json.RawMessage `json:"rows"`
	TotalPages  int               `json:"totalPages"`
	TotalCount  int               `json:"totalCount"`
	SearchAfter []json.RawMessage `json:"search_after"`
}

// FetchPaged fetches one page (or all pages when all=true) using page-based
// pagination, returning the concatenated rows and the reported total count.
func (c *Client) FetchPaged(path string, q url.Values, all bool) ([]json.RawMessage, int, error) {
	page := 1
	var rows []json.RawMessage
	total := 0
	for {
		q.Set("page", fmt.Sprintf("%d", page))
		body, err := c.GetRaw(path, q)
		if err != nil {
			return rows, total, err
		}
		var env envelope
		if err := json.Unmarshal(body, &env); err != nil {
			return rows, total, fmt.Errorf("parse response: %w", err)
		}
		if env.R != 0 {
			return rows, total, fmt.Errorf("API returned r=%d: %s", env.R, env.Msg)
		}
		var pd pageData
		if len(env.Data) > 0 && env.Data[0] == '[' {
			_ = json.Unmarshal(env.Data, &pd.Rows)
		} else {
			_ = json.Unmarshal(env.Data, &pd)
		}
		rows = append(rows, pd.Rows...)
		total = pd.TotalCount
		if !all || len(pd.Rows) == 0 || pd.TotalPages <= page {
			break
		}
		page++
	}
	return rows, total, nil
}

// FetchAllCursor fetches every row using ES search_after cursor paging
// (version=2). This bypasses the 10000 from+size hard cap. The cursor returned
// in data.search_after is sent back as PHP-array params (search_after[]=v1&...),
// the only form the API honours. Stops on empty page, missing cursor, an
// unchanged cursor (no progress), or when maxRecords (>0) is reached.
func (c *Client) FetchAllCursor(path string, q url.Values, maxRecords int) ([]json.RawMessage, int, error) {
	q.Set("version", "2")
	var rows []json.RawMessage
	total := 0
	var prev []string
	for {
		body, err := c.GetRaw(path, q)
		if err != nil {
			return rows, total, err
		}
		var env envelope
		if err := json.Unmarshal(body, &env); err != nil {
			return rows, total, fmt.Errorf("parse response: %w", err)
		}
		if env.R != 0 {
			return rows, total, fmt.Errorf("API returned r=%d: %s", env.R, env.Msg)
		}
		var pd pageData
		_ = json.Unmarshal(env.Data, &pd)
		rows = append(rows, pd.Rows...)
		total = pd.TotalCount

		if len(pd.Rows) == 0 || len(pd.SearchAfter) == 0 {
			break
		}
		cursor := rawSliceToStrings(pd.SearchAfter)
		if equalStrings(cursor, prev) { // no progress -> stop to avoid loop
			break
		}
		prev = cursor
		q["search_after[]"] = cursor
		if maxRecords > 0 && len(rows) >= maxRecords {
			break
		}
	}
	return rows, total, nil
}

// rawSliceToStrings renders each JSON cursor element as a query string value
// (JSON strings unquoted, numbers/others left as-is).
func rawSliceToStrings(raw []json.RawMessage) []string {
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		s := string(r)
		if len(s) >= 2 && s[0] == '"' {
			var v string
			if json.Unmarshal(r, &v) == nil {
				s = v
			}
		}
		out = append(out, s)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
