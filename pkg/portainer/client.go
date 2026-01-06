package portainer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"

	"github.com/portctl/portctl/pkg/httpclient"
)

// Client wraps the generic HTTP client with a thin Portainer-aware façade.
type Client struct {
	http *httpclient.Client
}

// New creates a Portainer client from the shared HTTP client.
func New(http *httpclient.Client) *Client {
	return &Client{http: http}
}

// ListEndpoints returns the configured environments/endpoints.
func (c *Client) ListEndpoints() ([]Endpoint, error) {
	resp, err := c.http.Request(http.MethodGet, "/api/endpoints", http.Header{}, nil, url.Values{})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("list endpoints failed: %s", resp.Status)
	}

	var data []Endpoint
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}

// ListStacks returns all stacks visible to the caller.
func (c *Client) ListStacks() ([]Stack, error) {
	resp, err := c.http.Request(http.MethodGet, "/api/stacks", http.Header{}, nil, url.Values{})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("list stacks failed: %s", resp.Status)
	}

	var data []Stack
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}

// ListContainers returns containers for a Docker endpoint via the proxy.
func (c *Client) ListContainers(endpointID int, all bool) ([]Container, error) {
	q := url.Values{}
	q.Set("all", strconv.FormatBool(all))

	proxyPath := path.Join("/api/endpoints", strconv.Itoa(endpointID), "docker/containers/json")
	resp, err := c.http.Request(http.MethodGet, proxyPath, http.Header{}, nil, q)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("list containers failed: %s", resp.Status)
	}

	var data []Container
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}
