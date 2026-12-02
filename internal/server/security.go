// Package server is the game's local HTTP server.
package server

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// cookieName holds the per-start token after the player opens the link
// printed in the terminal.
const cookieName = "gopher_token"

// secure wraps next with the protections a local server that runs code
// needs, because any website the player visits can send requests to it:
//   - Host must be this server on loopback (stops DNS rebinding),
//   - Origin, when sent, must be this server (stops cross-site requests),
//   - /api/ needs the token cookie (stops anything without the printed link).
//
// It also serves GET /auth?token=…, which swaps the token for the cookie.
func secure(port int, token string, next http.Handler) http.Handler {
	hosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
	}
	origins := map[string]bool{}
	for h := range hosts {
		origins["http://"+h] = true
	}
	validToken := func(got string) bool {
		return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[r.Host] {
			writeError(w, http.StatusForbidden, "unexpected Host header")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !origins[origin] {
			writeError(w, http.StatusForbidden, "cross-origin request refused")
			return
		}
		if r.URL.Path == "/auth" {
			if r.Method != http.MethodGet || !validToken(r.URL.Query().Get("token")) {
				writeError(w, http.StatusUnauthorized, "this link is out of date: open the link printed in your terminal")
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     cookieName,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			c, err := r.Cookie(cookieName)
			if err != nil || !validToken(c.Value) {
				writeError(w, http.StatusUnauthorized, "not connected: open the link printed in your terminal")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// writeError sends {"error": msg} with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
