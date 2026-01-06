package httpclient

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/portctl/portctl/pkg/config"
)

const DefaultTimeout = 30 * time.Second

// Client wraps http.Client with Portainer-specific helpers.
type Client struct {
	baseURL    *url.URL
	pathPrefix string
	http       *http.Client
	apiKey     string
	jwt        string
}

// NewClient constructs an HTTP client from a profile.
func NewClient(p *config.Profile) (*Client, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}

	tlsConfig, err := buildTLSConfig(p)
	if err != nil {
		return nil, err
	}

	timeout := p.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	httpClient := &http.Client{Transport: &http.Transport{TLSClientConfig: tlsConfig}, Timeout: timeout}

	parsed, err := url.Parse(p.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	return &Client{
		baseURL:    parsed,
		pathPrefix: strings.TrimSuffix(p.PathPrefix, "/"),
		http:       httpClient,
		apiKey:     p.APIKey,
		jwt:        p.JWT,
	}, nil
}

// Request builds and executes an HTTP request.
func (c *Client) Request(method, rawPath string, headers http.Header, body io.Reader, query url.Values) (*http.Response, error) {
	cleanPath := path.Join("/", c.pathPrefix, rawPath)
	u := *c.baseURL
	u.Path = cleanPath
	u.RawQuery = query.Encode()

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}

	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}

	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	if c.jwt != "" {
		req.Header.Set("Authorization", "Bearer "+c.jwt)
	}

	return c.http.Do(req)
}

// BaseURL returns the configured base URL string.
func (c *Client) BaseURL() string {
	return c.baseURL.String()
}

// APIKey returns the configured API key.
func (c *Client) APIKey() string {
	return c.apiKey
}

// JWT returns the configured JWT token.
func (c *Client) JWT() string {
	return c.jwt
}

func buildTLSConfig(p *config.Profile) (*tls.Config, error) {
	cfg := &tls.Config{InsecureSkipVerify: p.Insecure} //nolint:gosec

	if p.CAFile != "" {
		pool, err := x509.SystemCertPool()
		if err != nil {
			pool = x509.NewCertPool()
		}
		caPEM, err := os.ReadFile(p.CAFile)
		if err != nil {
			return nil, fmt.Errorf("reading CA file: %w", err)
		}
		if ok := pool.AppendCertsFromPEM(caPEM); !ok {
			return nil, fmt.Errorf("failed to append CA file")
		}
		cfg.RootCAs = pool
	}

	if p.ClientCert != "" && p.ClientKey != "" {
		cert, err := tls.LoadX509KeyPair(p.ClientCert, p.ClientKey)
		if err != nil {
			return nil, fmt.Errorf("loading client certificate: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}

	return cfg, nil
}
