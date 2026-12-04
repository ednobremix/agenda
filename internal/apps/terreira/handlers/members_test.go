package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestSecureMemberCookie(t *testing.T) {
	for _, tc := range []struct {
		url, remote string
		secure      bool
	}{
		{"http://localhost:8080/", "127.0.0.1:1234", false},
		{"http://localhost:8080/", "[::1]:1234", false},
		{"https://localhost:8080/", "127.0.0.1:1234", true},
		{"http://localhost:8080/", "192.0.2.1:1234", true},
		{"http://example.com/", "127.0.0.1:1234", true},
	} {
		r := httptest.NewRequest("GET", tc.url, nil)
		r.RemoteAddr = tc.remote
		if got := secureMemberCookie(r); got != tc.secure {
			t.Errorf("%s %s: got %t", tc.url, tc.remote, got)
		}
	}
}
