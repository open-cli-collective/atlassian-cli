package client

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Send is http.Client.Do, except that the URL in an error has no userinfo, query
// or fragment. net/http quotes the URL that failed, and a download is redirected
// to a signed media URL whose query is enough to read the file.
func (c *Client) Send(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		urlErr.URL = withoutURLSecrets(urlErr.URL)
		if strings.HasPrefix(urlErr.Err.Error(), "failed to parse Location header") {
			urlErr.Err = errors.New("redirected to an invalid URL")
		}
	}
	return resp, err
}

func withoutURLSecrets(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "<unparseable URL>"
	}
	u.User, u.RawQuery, u.ForceQuery, u.Fragment = nil, "", false, ""
	return u.String()
}
