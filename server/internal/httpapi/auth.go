package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
)

const sessionCookieName = "gymops_session"

type actorContextKey struct{}
type csrfContextKey struct{}
type tokenContextKey struct{}

func authenticationMiddleware(identity *auth.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicRoute(r) {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Silakan masuk untuk melanjutkan")
			return
		}
		session, err := identity.GetSession(r.Context(), cookie.Value)
		if err != nil {
			clearSessionCookie(w, false)
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sesi berakhir. Silakan masuk kembali")
			return
		}
		if requiresCSRF(r.Method) && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(session.CSRFToken)) != 1 {
			writeError(w, http.StatusForbidden, "INVALID_CSRF", "Permintaan keamanan tidak valid. Muat ulang halaman")
			return
		}
		actor := gym.Actor{ID: session.User.ID, Name: session.User.Name, Role: session.User.Role, BranchScope: session.User.BranchScope, Authenticated: true}
		ctx := context.WithValue(r.Context(), actorContextKey{}, actor)
		ctx = context.WithValue(ctx, csrfContextKey{}, session.CSRFToken)
		ctx = context.WithValue(ctx, tokenContextKey{}, cookie.Value)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublicRoute(r *http.Request) bool {
	return r.Method == http.MethodOptions || r.URL.Path == "/healthz" ||
		(strings.HasPrefix(r.URL.Path, "/api/v1/kiosk/") && (r.Method == http.MethodPost || r.Method == http.MethodGet)) ||
		(r.Method == http.MethodPost && (r.URL.Path == "/api/v1/auth/login" || r.URL.Path == "/api/v1/auth/mfa/verify"))
}

func requiresCSRF(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

func actorFromContext(ctx context.Context) gym.Actor {
	actor, _ := ctx.Value(actorContextKey{}).(gym.Actor)
	return actor
}

func csrfFromContext(ctx context.Context) string {
	value, _ := ctx.Value(csrfContextKey{}).(string)
	return value
}

func sessionTokenFromContext(ctx context.Context) string {
	value, _ := ctx.Value(tokenContextKey{}).(string)
	return value
}

func setSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: token, Path: "/", MaxAge: 12 * 60 * 60, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

func clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}
