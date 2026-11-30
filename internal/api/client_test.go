package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCheckSchemeRejectsPlainHTTP(t *testing.T) {
	c := New("http://api.evil.example.com", "tok")
	if err := c.checkScheme(); err == nil {
		t.Fatal("plain http to remote host must be refused")
	}
}

func TestCheckSchemeAllowsLocalhost(t *testing.T) {
	for _, u := range []string{"http://localhost:8080", "http://127.0.0.1:9090", "http://[::1]:8080"} {
		c := New(u, "tok")
		if err := c.checkScheme(); err != nil {
			t.Fatalf("localhost variant %s should be allowed: %v", u, err)
		}
	}
}

func TestCheckSchemeAllowsHTTPS(t *testing.T) {
	c := New("https://api.uptriva.com", "tok")
	if err := c.checkScheme(); err != nil {
		t.Fatalf("https must be allowed: %v", err)
	}
}

func TestAuthHeaderSet(t *testing.T) {
	var gotAuth string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte("{}"))
	}))
	defer srv.Close()
	c := New(srv.URL, "secret-token")
	c.http = srv.Client()
	var out map[string]any
	if err := c.Get("/test", &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer secret-token" {
		t.Fatalf("wrong auth header: %q", gotAuth)
	}
}

func TestErrorMessageSanitized(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"error":"bad\x1b[2Jinput"}`))
	}))
	defer srv.Close()
	c := New(srv.URL, "tok")
	c.http = srv.Client()
	var out map[string]any
	err := c.Get("/x", &out)
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.ContainsRune(err.Error(), 0x1b) {
		t.Fatalf("escape sequence leaked into error: %q", err.Error())
	}
}

func TestOversizedResponseCapped(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(make([]byte, maxBodyBytes+1024))
	}))
	defer srv.Close()
	c := New(srv.URL, "tok")
	c.http = srv.Client()
	err := c.Get("/x", nil)
	if err == nil {
		t.Fatal("invalid json should error, but must not hang or OOM")
	}
}
