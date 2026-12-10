// Package client provides an HTTP client for Atlassian REST APIs.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/open-cli-collective/atlassian-go/auth"
	"github.com/open-cli-collective/atlassian-go/errors"
)

// Client is an HTTP client for Atlassian APIs.
type Client struct {
	// BaseURL is the base URL for API requests (e.g., "https://example.atlassian.net/wiki").
	BaseURL string

	// AuthHeader is the pre-computed Authorization header value.
	AuthHeader string

	// httpClient is reached through Send, which keeps secrets out of its errors.
	httpClient *http.Client

	// Verbose enables request/response logging.
	Verbose bool

	// VerboseOut is the writer for verbose output.
	VerboseOut io.Writer
}

// New creates a new API client.
//
// The baseURL should include any required path prefix (e.g., "/wiki" for Confluence).
// The email and apiToken are used to generate Basic authentication.
func New(baseURL, email, apiToken string, opts *Options) *Client {
	baseURL = strings.TrimSuffix(baseURL, "/")

	var timeout = DefaultTimeout
	var verbose bool
	var verboseOut io.Writer = os.Stderr
	var authHeader string

	if opts != nil {
		timeout = opts.timeoutOrDefault()
		verbose = opts.Verbose
		if opts.VerboseOut != nil {
			verboseOut = opts.VerboseOut
		}
		authHeader = opts.AuthHeader
	}

	if authHeader == "" {
		authHeader = auth.BasicAuthHeader(email, apiToken)
	}

	return &Client{
		BaseURL:    baseURL,
		AuthHeader: authHeader,
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: newTransport(),
		},
		Verbose:    verbose,
		VerboseOut: verboseOut,
	}
}

// newTransport returns a connection pool owned by one Client. Sharing
// http.DefaultTransport lets unrelated code that calls its
// CloseIdleConnections (httptest.Server.Close does, for example) close a
// connection that net/http has already returned to the idle pool while the
// response for a bodiless request (such as a 204) is still being handed to
// the caller, which fails that request with "CloseIdleConnections called".
func newTransport() http.RoundTripper {
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		return t.Clone()
	}
	return http.DefaultTransport
}

// Do executes an HTTP request with the given method, path, and optional body.
//
// The path can be either relative to the BaseURL (e.g., "/rest/api/3/issue")
// or an absolute URL (e.g., "https://example.com/api/resource").
// If body is not nil, it will be JSON-encoded.
// Returns the response body or an error (which may be an *errors.APIError).
func (c *Client) Do(ctx context.Context, method, path string, body any) ([]byte, error) {
	return c.DoWithHeaders(ctx, method, path, body, nil)
}

// DoWithHeaders is Do with additional request headers. Extra headers are
// applied after the defaults, so they can add to but not replace
// Authorization, Accept, or Content-Type.
func (c *Client) DoWithHeaders(ctx context.Context, method, path string, body any, headers map[string]string) ([]byte, error) {
	var url string

	// Check if path is an absolute URL
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		url = path
	} else {
		// Ensure path starts with /
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		url = c.BaseURL + path
	}

	var jsonBody []byte
	var reqBody io.Reader
	if body != nil {
		var err error
		jsonBody, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", c.AuthHeader)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		if req.Header.Get(name) == "" {
			req.Header.Set(name, value)
		}
	}

	if c.Verbose {
		_, _ = fmt.Fprintf(c.VerboseOut, "→ %s %s\n", method, url)
		if jsonBody != nil {
			_, _ = fmt.Fprintf(c.VerboseOut, "→ body: %s\n", bodyForLog(ctx, jsonBody))
		}
	}

	resp, err := c.Send(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if c.Verbose {
		_, _ = fmt.Fprintf(c.VerboseOut, "← %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))
		if resp.StatusCode >= 400 && len(respBody) > 0 {
			_, _ = fmt.Fprintf(c.VerboseOut, "← body: %s\n", bodyForLog(ctx, respBody))
		}
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		return nil, errors.ParseAPIError(resp.StatusCode, respBody)
	}

	return respBody, nil
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, path string) ([]byte, error) {
	return c.Do(ctx, http.MethodGet, path, nil)
}

// Post performs a POST request with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) ([]byte, error) {
	return c.Do(ctx, http.MethodPost, path, body)
}

// Put performs a PUT request with a JSON body.
func (c *Client) Put(ctx context.Context, path string, body any) ([]byte, error) {
	return c.Do(ctx, http.MethodPut, path, body)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) ([]byte, error) {
	return c.Do(ctx, http.MethodDelete, path, nil)
}

type secretBodyKey struct{}

// WithSecretBody marks a request whose body can hold a secret, so verbose output
// says there was a request or response body without showing it.
func WithSecretBody(ctx context.Context) context.Context {
	return context.WithValue(ctx, secretBodyKey{}, true)
}

func bodyForLog(ctx context.Context, b []byte) []byte {
	if ctx.Value(secretBodyKey{}) != nil {
		return []byte("<not shown: it can hold secrets>")
	}
	return truncateForLog(b)
}

// maxVerboseBodyLog caps the bytes shown for any single body in verbose output.
const maxVerboseBodyLog = 4096

// truncateForLog returns b unchanged if within the cap, otherwise a copy of the
// first maxVerboseBodyLog bytes followed by a "...[truncated]" suffix. The cut
// is byte-oriented and may split a multi-byte UTF-8 rune; acceptable for a
// human-read verbose log line where the suffix marker makes truncation obvious.
func truncateForLog(b []byte) []byte {
	if len(b) <= maxVerboseBodyLog {
		return b
	}
	out := make([]byte, 0, maxVerboseBodyLog+len("...[truncated]"))
	out = append(out, b[:maxVerboseBodyLog]...)
	out = append(out, "...[truncated]"...)
	return out
}
