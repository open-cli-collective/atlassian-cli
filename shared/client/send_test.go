package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestClient_Send_ErrorHidesSignedURL(t *testing.T) {
	t.Parallel()
	dead := httptest.NewServer(nil)
	dead.Close()
	signed := strings.Replace(dead.URL, "://", "://media-user:media-password@", 1) +
		"/file/abc?token=signed-url-token#fragment"
	site := httptest.NewServer(http.RedirectHandler(signed, http.StatusFound))
	defer site.Close()

	c := New(site.URL, "user@example.com", "token", nil)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, site.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Send(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected the redirect to a closed server to fail")
	}

	for _, secret := range []string{"signed-url-token", "media-user", "media-password", "fragment"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error quotes %q: %v", secret, err)
		}
	}
	if want := dead.URL + "/file/abc"; !strings.Contains(err.Error(), want) {
		t.Errorf("error should still name %s: %v", want, err)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Errorf("error should still be a *url.Error: %T", err)
	}
}

func TestClient_Send_ErrorHidesInvalidRedirect(t *testing.T) {
	t.Parallel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "https://media.example.com/%zz?token=signed-url-token")
		w.WriteHeader(http.StatusFound)
	}))
	defer site.Close()

	c := New(site.URL, "user@example.com", "token", nil)
	_, err := c.Get(context.Background(), "/")
	if err == nil || strings.Contains(err.Error(), "signed-url-token") {
		t.Errorf("want an error without the token, got: %v", err)
	}
}

func TestClient_Do_ErrorHidesQuery(t *testing.T) {
	t.Parallel()
	dead := httptest.NewServer(nil)
	dead.Close()

	c := New(dead.URL, "user@example.com", "token", nil)
	_, err := c.Get(context.Background(), "/path?token=query-token")
	if err == nil {
		t.Fatal("expected an error from a closed server")
	}
	if strings.Contains(err.Error(), "query-token") {
		t.Errorf("error quotes the query: %v", err)
	}
}
