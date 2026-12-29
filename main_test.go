package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDotToASCII(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		status  int
		body    string
		wantErr bool
	}{
		{200, "┌─┐", false}, {200, "", true}, {503, "Service unavailable", true},
	} {
		http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("src") != "graph {a -- b}" || req.URL.Query().Get("boxart") != "1" {
				t.Fatalf("unexpected query: %v", req.URL.Query())
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		got, err := dotToAscii("graph {a -- b}", true)
		if (err != nil) != tc.wantErr || (tc.wantErr && got != "") || (!tc.wantErr && got != tc.body) {
			t.Errorf("status %d, body %q: got %q, error %v", tc.status, tc.body, got, err)
		}
	}
}
