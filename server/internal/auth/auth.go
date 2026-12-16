// Package auth implements the single-user login: a password from env and an
// HMAC-signed, expiring session cookie. No server-side session state.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const cookieName = "cctv_session"

type Auth struct {
	password string
	key      []byte
	ttl      time.Duration
	now      func() time.Time
}

func New(password, sessionKey string) *Auth {
	return &Auth{password: password, key: []byte(sessionKey), ttl: 30 * 24 * time.Hour, now: time.Now}
}

func (a *Auth) CheckPassword(p string) bool {
	// Hash both sides so the comparison is constant-time regardless of length.
	x, y := sha256.Sum256([]byte(p)), sha256.Sum256([]byte(a.password))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func (a *Auth) sign(payload string) string {
	m := hmac.New(sha256.New, a.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *Auth) token() string {
	exp := strconv.FormatInt(a.now().Add(a.ttl).Unix(), 10)
	return exp + "." + a.sign(exp)
}

func (a *Auth) valid(tok string) bool {
	exp, sig, ok := strings.Cut(tok, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(a.sign(exp))) {
		return false
	}
	n, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && a.now().Unix() < n
}

// secure reports whether the client reached us over HTTPS, directly or through a
// proxy such as `tailscale serve`, so the cookie is only marked Secure when it can be kept.
func secure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func (a *Auth) SetCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: a.token(), Path: "/", HttpOnly: true,
		Secure: secure(r), SameSite: http.SameSiteLaxMode, MaxAge: int(a.ttl.Seconds())})
}

func (a *Auth) ClearCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: secure(r), SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (a *Auth) Authenticated(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	return err == nil && a.valid(c.Value)
}

// Require answers 401 unless the request carries a valid session.
func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.Authenticated(r) {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
