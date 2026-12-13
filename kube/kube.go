// Package kube is a small client for the Kubernetes API, enough for Rackhand's modules to read
// resources and make runtime changes such as a restart or a Flux reconcile. Inside a cluster it
// uses the pod's service account; elsewhere, an address and a bearer token.
package kube

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/labnet"
)

// serviceAccount is where Kubernetes mounts a pod's credentials. A variable so tests can point it
// elsewhere.
var serviceAccount = "/var/run/secrets/kubernetes.io/serviceaccount"

// ErrNotFound is a 404 from the API, such as a resource type the cluster doesn't have.
var ErrNotFound = errors.New("not found")

type Client struct {
	base  string
	token string
	http  *http.Client
}

// FromSettings builds a client from a module's url, token and skip_tls_verify settings. With no
// address it uses the service account of the pod Rackhand runs in.
func FromSettings(settings core.Settings) (*Client, error) {
	address := strings.TrimRight(strings.TrimSpace(settings["url"]), "/")
	token := strings.TrimSpace(settings["token"])
	httpClient := labnet.Client(10*time.Second, settings.Bool("skip_tls_verify"))

	if address == "" {
		host, port := os.Getenv("KUBERNETES_SERVICE_HOST"), os.Getenv("KUBERNETES_SERVICE_PORT")
		if host == "" {
			return nil, &actions.Problem{Field: "url", Message: "Rackhand isn't running in a cluster, so enter the API server's address and a token."}
		}
		address = "https://" + net.JoinHostPort(host, port)
		if token == "" {
			data, err := os.ReadFile(serviceAccount + "/token")
			if err != nil {
				return nil, &actions.Problem{Field: "token", Message: "The pod has no service account token. Mount one or enter a token."}
			}
			token = strings.TrimSpace(string(data))
		}
		if ca, err := os.ReadFile(serviceAccount + "/ca.crt"); err == nil && !settings.Bool("skip_tls_verify") {
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(ca)
			transport := httpClient.Transport.(*http.Transport)
			transport.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
		}
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, &actions.Problem{Field: "url", Message: "Enter the API server's address, such as https://10.0.10.10:6443."}
	}
	if token == "" {
		return nil, &actions.Problem{Field: "token", Message: "Enter a service account token."}
	}

	return &Client{base: address, token: token, http: httpClient}, nil
}

// Get reads path, such as /api/v1/nodes, into into.
func (c *Client) Get(ctx context.Context, path string, into any) error {
	return c.Do(ctx, http.MethodGet, path, "", nil, into)
}

// MergePatch applies a JSON merge patch to the object at path.
func (c *Client) MergePatch(ctx context.Context, path string, patch any) error {
	return c.Do(ctx, http.MethodPatch, path, "application/merge-patch+json", patch, nil)
}

// Create posts a new object to the collection at path.
func (c *Client) Create(ctx context.Context, path string, object, into any) error {
	return c.Do(ctx, http.MethodPost, path, "application/json", object, into)
}

func (c *Client) Do(ctx context.Context, method, path, contentType string, body, into any) error {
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
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("couldn't reach Kubernetes: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var status struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &status)
		switch res.StatusCode {
		case http.StatusUnauthorized:
			return errors.New("Kubernetes refused the token")
		case http.StatusForbidden:
			return fmt.Errorf("the service account isn't allowed to do that: %s", status.Message)
		case http.StatusNotFound:
			return ErrNotFound
		}
		if status.Message != "" {
			return errors.New(status.Message)
		}
		return fmt.Errorf("Kubernetes answered %s", res.Status)
	}
	if into == nil {
		return nil
	}

	return json.Unmarshal(data, into)
}

// Condition is a status condition, such as Ready.
type Condition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason"`
	Message            string    `json:"message"`
	LastTransitionTime time.Time `json:"lastTransitionTime"`
}

// Find returns the condition of the given type.
func Find(conditions []Condition, kind string) (Condition, bool) {
	for _, c := range conditions {
		if c.Type == kind {
			return c, true
		}
	}
	return Condition{}, false
}

// Meta is the part of an object's metadata Rackhand reads.
type Meta struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace"`
	UID               string            `json:"uid"`
	Labels            map[string]string `json:"labels"`
	Annotations       map[string]string `json:"annotations"`
	CreationTimestamp time.Time         `json:"creationTimestamp"`
	OwnerReferences   []struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		UID  string `json:"uid"`
	} `json:"ownerReferences"`
}

// List is a list response: {"items": [...]}.
type List[T any] struct {
	Items []T `json:"items"`
}
