package main

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicImageAddresses(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "::1", "10.0.0.1", "169.254.1.1", "fc00::1", "::ffff:192.168.1.1"} {
		if publicImageIP(net.ParseIP(addr)) {
			t.Errorf("accepted non-public address %s", addr)
		}
	}
	if !publicImageIP(net.ParseIP("8.8.8.8")) {
		t.Error("rejected a public address")
	}
}

func TestRemoteImageRedirectPolicy(t *testing.T) {
	for _, target := range []string{"http://2130706433/", "http://not-allowed.invalid/"} {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target, http.StatusFound)
		}))
		client := http.Client{Transport: imageOrigins(parseOrigins(origin.URL))}
		_, err := client.Get(origin.URL)
		origin.Close()
		if !errors.Is(err, ErrInvalidImageURL) {
			t.Fatalf("expected destination policy rejection, got %v", err)
		}
	}
}

func TestAmbiguousIPIsRejectedWithoutOrigins(t *testing.T) {
	for _, host := range []string{"2130706433", "127.1", "0177.0.0.1", "0x7f000001"} {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		if _, err := (imageOrigins(nil)).RoundTrip(req); err != ErrInvalidImageURL {
			t.Errorf("%s: expected invalid image URL, got %v", host, err)
		}
	}
}

func TestPublicHealthResponse(t *testing.T) {
	res := httptest.NewRecorder()
	NewServerMux(ServerOptions{}).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health", nil))
	if res.Code != http.StatusOK || res.Body.String() != `{"status":"ok"}` || res.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected health response: %d %s", res.Code, res.Body.String())
	}
}
