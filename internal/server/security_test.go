package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	testPort  = 8042
	testToken = "T"
	goodHost  = "127.0.0.1:8042"
)

func secured() http.Handler {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	return secure(testPort, testToken, ok)
}

type reqOpt func(r *http.Request)

func withHost(h string) reqOpt   { return func(r *http.Request) { r.Host = h } }
func withOrigin(o string) reqOpt { return func(r *http.Request) { r.Header.Set("Origin", o) } }
func withCookie(v string) reqOpt {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: cookieName, Value: v}) }
}

func do(h http.Handler, method, target string, opts ...reqOpt) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Host = goodHost
	for _, o := range opts {
		o(r)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Errorf("status = %d, want %d (body %q)", w.Code, want, w.Body.String())
	}
	if want >= 400 && !strings.Contains(w.Body.String(), `"error"`) {
		t.Errorf("error body %q is not JSON {\"error\": ...}", w.Body.String())
	}
}

func TestRejectsForeignHost(t *testing.T) {
	for _, host := range []string{"evil.example:8042", "127.0.0.1:9999", "evil.example"} {
		t.Run(host, func(t *testing.T) {
			expectStatus(t, do(secured(), "GET", "/", withHost(host)), http.StatusForbidden)
		})
	}
}

func TestAcceptsLoopbackHosts(t *testing.T) {
	for _, host := range []string{"127.0.0.1:8042", "localhost:8042"} {
		t.Run(host, func(t *testing.T) {
			expectStatus(t, do(secured(), "GET", "/", withHost(host)), http.StatusOK)
		})
	}
}

func TestRejectsCrossOrigin(t *testing.T) {
	for _, origin := range []string{"https://evil.example", "null", "http://127.0.0.1:9999"} {
		t.Run(origin, func(t *testing.T) {
			w := do(secured(), "POST", "/api/state", withOrigin(origin), withCookie(testToken))
			expectStatus(t, w, http.StatusForbidden)
		})
	}
	w := do(secured(), "POST", "/api/state", withOrigin("http://localhost:8042"), withCookie(testToken))
	expectStatus(t, w, http.StatusOK)
}

func TestAPIRequiresToken(t *testing.T) {
	expectStatus(t, do(secured(), "GET", "/api/state"), http.StatusUnauthorized)
	expectStatus(t, do(secured(), "GET", "/api/state", withCookie("wrong")), http.StatusUnauthorized)
	expectStatus(t, do(secured(), "GET", "/api/state", withCookie(testToken)), http.StatusOK)
}

func TestAuthExchange(t *testing.T) {
	w := do(secured(), "GET", "/auth?token="+testToken)
	expectStatus(t, w, http.StatusSeeOther)
	if loc := w.Header().Get("Location"); loc != "/" {
		t.Errorf("Location = %q, want /", loc)
	}
	cookie := w.Header().Get("Set-Cookie")
	for _, part := range []string{cookieName + "=" + testToken, "HttpOnly", "SameSite=Strict", "Path=/"} {
		if !strings.Contains(cookie, part) {
			t.Errorf("Set-Cookie %q lacks %q", cookie, part)
		}
	}
	expectStatus(t, do(secured(), "GET", "/auth?token=x"), http.StatusUnauthorized)
}

func TestStaticNeedsNoToken(t *testing.T) {
	expectStatus(t, do(secured(), "GET", "/"), http.StatusOK)
}
