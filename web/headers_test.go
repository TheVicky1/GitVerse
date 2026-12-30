// web/headers_test.go
package web

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestSecurityHeaders_exactValues(t *testing.T) {
	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}
	for _, h := range SecurityHeaders() {
		if h.Key == "Content-Security-Policy" {
			continue // checked by directive below
		}
		if value, ok := want[h.Key]; !ok || h.Value != value {
			t.Errorf("%s = %q, want %q", h.Key, h.Value, value)
		}
		delete(want, h.Key)
	}
	for key := range want {
		t.Errorf("%s is missing", key)
	}
}

func TestSecurityHeaders_cspDirectives(t *testing.T) {
	w := httptest.NewRecorder()
	setSecurityHeaders(w)
	directives := map[string][]string{}
	for _, d := range strings.Split(w.Header().Get("Content-Security-Policy"), ";") {
		if f := strings.Fields(d); len(f) > 0 {
			directives[f[0]] = f[1:]
		}
	}
	for name, want := range map[string][]string{
		"default-src":     {"'self'"},
		"script-src":      {"'self'", "https://www.googletagmanager.com"},
		"style-src":       {"'self'"},
		"base-uri":        {"'self'"},
		"object-src":      {"'none'"},
		"form-action":     {"'self'", "https://github.com"},
		"frame-ancestors": {"'none'"},
	} {
		if got := directives[name]; !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestSetSecurityHeaders_writesEveryHeader(t *testing.T) {
	w := httptest.NewRecorder()
	w.Header().Set("Referrer-Policy", "unsafe-url")
	setSecurityHeaders(w)
	for _, h := range SecurityHeaders() {
		if got := w.Header().Values(h.Key); !slices.Equal(got, []string{h.Value}) {
			t.Errorf("%s = %q, want only %q", h.Key, got, h.Value)
		}
	}
}
