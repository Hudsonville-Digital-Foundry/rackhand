package truenas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/labnet"
)

// client is one signed-in JSON-RPC connection to TrueNAS's middleware, at /api/current. TrueNAS
// removed its REST API, so this is the only way in.
type client struct {
	conn *websocket.Conn
	next int
}

const timeout = 10 * time.Second

func endpoint(settings core.Settings) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(settings["url"]), "/"))
	if err != nil || u.Host == "" {
		return "", &actions.Problem{Field: "url", Message: "Enter the address you open TrueNAS at, such as https://nas.lab.example."}
	}
	switch u.Scheme {
	case "https", "wss":
		u.Scheme = "wss"
	case "http", "ws":
		u.Scheme = "ws"
	default:
		return "", &actions.Problem{Field: "url", Message: "Enter the address you open TrueNAS at, such as https://nas.lab.example."}
	}
	u.Path = "/api/current"

	return u.String(), nil
}

// connect opens a connection and signs in with the API key.
func connect(ctx context.Context, settings core.Settings) (*client, error) {
	address, err := endpoint(settings)
	if err != nil {
		return nil, err
	}
	httpClient := &http.Client{Transport: labnet.Client(timeout, settings.Bool("skip_tls_verify")).Transport}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, _, err := websocket.Dial(dialCtx, address, &websocket.DialOptions{HTTPClient: httpClient})
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("couldn't reach TrueNAS: %w", err)
	}
	conn.SetReadLimit(16 << 20)
	c := &client{conn: conn}

	username := strings.TrimSpace(settings["username"])
	if username == "" {
		username = "truenas_admin"
	}
	var login struct {
		ResponseType string `json:"response_type"`
	}
	err = c.call(ctx, "auth.login_ex", []any{map[string]any{
		"mechanism": "API_KEY_PLAIN", "username": username, "api_key": strings.TrimSpace(settings["api_key"]),
	}}, &login)
	if err == nil && login.ResponseType != "SUCCESS" {
		err = &actions.Problem{Field: "api_key", Message: "TrueNAS refused the API key for " + username + "."}
	}
	if err != nil {
		c.close()
		return nil, err
	}

	return c, nil
}

func (c *client) close() { _ = c.conn.Close(websocket.StatusNormalClosure, "") }

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Reason string `json:"reason"`
	} `json:"data"`
}

func (e *rpcError) Error() string {
	if e.Data.Reason != "" {
		return strings.TrimSpace(e.Data.Reason)
	}
	return e.Message
}

// call runs one method and waits for its answer, skipping any event TrueNAS sends in between.
func (c *client) call(ctx context.Context, method string, params []any, into any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c.next++
	id := c.next
	if params == nil {
		params = []any{}
	}
	request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	if err != nil {
		return err
	}
	if err := c.conn.Write(ctx, websocket.MessageText, request); err != nil {
		return fmt.Errorf("couldn't reach TrueNAS: %w", err)
	}
	for {
		_, data, err := c.conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("TrueNAS stopped answering: %w", err)
		}
		var response struct {
			ID     *int            `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *rpcError       `json:"error"`
		}
		if json.Unmarshal(data, &response) != nil || response.ID == nil || *response.ID != id {
			continue
		}
		if response.Error != nil {
			return response.Error
		}
		if into == nil {
			return nil
		}
		return json.Unmarshal(response.Result, into)
	}
}

// stamp is a time from the middleware, which sends {"$date": milliseconds}.
type stamp struct{ time.Time }

func (s *stamp) UnmarshalJSON(data []byte) error {
	var wrapped struct {
		Date int64 `json:"$date"`
	}
	if json.Unmarshal(data, &wrapped) == nil && wrapped.Date != 0 {
		s.Time = time.UnixMilli(wrapped.Date).UTC()
		return nil
	}
	var seconds float64
	if json.Unmarshal(data, &seconds) == nil && seconds > 0 {
		s.Time = time.Unix(int64(seconds), 0).UTC()
		return nil
	}
	var text string
	if json.Unmarshal(data, &text) == nil && text != "" {
		if t, err := time.Parse(time.RFC3339, text); err == nil {
			s.Time = t.UTC()
		}
	}
	return nil
}

func (s stamp) MarshalJSON() ([]byte, error) {
	if s.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(s.Time)
}
