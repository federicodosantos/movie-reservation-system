package handler

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
)

const authSessionKey = "authenticatedData"

type AuthSession struct {
	UserID int64
	RoleID int
}

type Middleware struct {
	scs *scs.SessionManager
}

func NewMiddleware(scs *scs.SessionManager) *Middleware {
	return &Middleware{
		scs: scs,
	}
}

func (m *Middleware) getAuthUser(r *http.Request) (AuthSession, bool) {
	auth, ok := m.scs.Get(r.Context(), authSessionKey).(AuthSession)
	if !ok {
		return AuthSession{}, false
	}

	return auth, auth.UserID > 0
}

func (m *Middleware) RequireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// get user id from session data in request context
		auth, ok := m.getAuthUser(r)
		if !ok || auth.UserID < 1 { // check if user id is valid
			writeError(w, http.StatusUnauthorized, ErrorResponse{
				Error: APIError{
					Code:    "SESSION_INVALID",
					Message: "session invalid, please login again!",
				},
			})
			return
		}

		// move to next handler
		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ok := m.getAuthUser(r)
		if !ok || auth.UserID < 1 {
			writeError(w, http.StatusUnauthorized, ErrorResponse{
				Error: APIError{
					Code:    "SESSION_INVALID",
					Message: "session invalid, please login again!",
				},
			})
			return
		}
		const adminRoleID = 1
		if auth.RoleID != adminRoleID {
			writeError(w, http.StatusForbidden, ErrorResponse{
				Error: APIError{
					Code:    "FORBIDDEN",
					Message: "admin access required!",
				},
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
