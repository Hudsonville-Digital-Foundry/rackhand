package unifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/labnet"
)

// client calls the UniFi Network application's official Integration API with an API key.
type client struct {
	base string
	key  string
	http *http.Client
}

func clientOf(settings core.Settings) (*client, error) {
	base := strings.TrimRight(strings.TrimSpace(settings["url"]), "/")
	base = strings.TrimSuffix(strings.TrimSuffix(base, "/v1"), "/proxy/network/integration")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, &actions.Problem{Field: "url", Message: "Enter the address of your UniFi console, such as https://10.0.0.1."}
	}

	return &client{
		base: base + "/proxy/network/integration/v1",
		key:  strings.TrimSpace(settings["api_key"]),
		http: labnet.Client(8*time.Second, settings.Bool("skip_tls_verify")),
	}, nil
}

func (c *client) get(ctx context.Context, path string, into any) error {
	return c.do(ctx, http.MethodGet, path, nil, into)
}

// all reads every page of a list, up to a limit that keeps a huge site from stalling the page.
func all[T any](ctx context.Context, c *client, path string) ([]T, error) {
	items := []T{}
	for offset := 0; offset < 2000; offset += 200 {
		var page struct {
			Data       []T `json:"data"`
			TotalCount int `json:"totalCount"`
		}
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		if err := c.get(ctx, fmt.Sprintf("%s%soffset=%d&limit=200", path, sep, offset), &page); err != nil {
			return nil, err
		}
		items = append(items, page.Data...)
		if len(page.Data) < 200 || len(items) >= page.TotalCount {
			break
		}
	}

	return items, nil
}

func (c *client) do(ctx context.Context, method, path string, body, into any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-KEY", c.key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("couldn't reach UniFi: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var problem struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &problem)
		switch {
		case res.StatusCode == http.StatusUnauthorized:
			return errors.New("UniFi refused the API key")
		case res.StatusCode == http.StatusForbidden:
			return errors.New("the API key isn't allowed to do that")
		case problem.Message != "":
			return errors.New(strings.TrimSuffix(problem.Message, "."))
		}
		return fmt.Errorf("UniFi answered %s", res.Status)
	}
	if into == nil || len(data) == 0 {
		return nil
	}

	return json.Unmarshal(data, into)
}
