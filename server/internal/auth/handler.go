package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	plt_http "server/internal/platform/httpx"
)

const apiPrefix = "/api/v1/auth"

const refreshCookieName = "refresh_token"

type HttpsHandler struct {
	svc *Service
}

func NewHandler(svc *Service) *HttpsHandler {
	return &HttpsHandler{svc: svc}
}

func (h *HttpsHandler) GetHandlers() []plt_http.HandlerWithApi {
	return []plt_http.HandlerWithApi{
		{ApiPath: "POST " + apiPrefix + "/register", HandlerFunc: h.register},
		{ApiPath: "POST " + apiPrefix + "/login", HandlerFunc: h.login},
		{ApiPath: "POST " + apiPrefix + "/refresh", HandlerFunc: h.refresh},
		{ApiPath: "POST " + apiPrefix + "/logout", HandlerFunc: h.logout},
		{ApiPath: "GET /healthz", HandlerFunc: healthz},
	}
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type registerResponse struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

type sessionResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	UserID      int64  `json:"user_id"`
}

// register: {username, password} -> 201 {user_id, username} | 400 invalid_username/invalid_password | 409 username_taken
func (h *HttpsHandler) register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !plt_http.DecodeJSON(w, r, &req) {
		return
	}

	user, err := h.svc.Register(r.Context(), req.Username, req.Password)
	switch {
	case errors.Is(err, ErrInvalidUsername):
		plt_http.WriteError(w, http.StatusBadRequest, "invalid_username")
	case errors.Is(err, ErrInvalidPassword):
		plt_http.WriteError(w, http.StatusBadRequest, "invalid_password")
	case errors.Is(err, ErrUsernameTaken):
		plt_http.WriteError(w, http.StatusConflict, "username_taken")
	case err != nil:
		slog.ErrorContext(r.Context(), "register failed", "err", err)
		plt_http.WriteError(w, http.StatusInternalServerError, "internal_error")
	default:
		plt_http.WriteJSON(w, http.StatusCreated, registerResponse{UserID: user.ID, Username: user.Username})
	}
}

// login: {username, password} -> 200 {access_token, token_type, expires_in, user_id} + refresh cookie | 401 invalid_credentials
func (h *HttpsHandler) login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !plt_http.DecodeJSON(w, r, &req) {
		return
	}

	session, err := h.svc.Login(r.Context(), req.Username, req.Password, r.UserAgent())
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		plt_http.WriteError(w, http.StatusUnauthorized, "invalid_credentials")
	case err != nil:
		slog.ErrorContext(r.Context(), "login failed", "err", err)
		plt_http.WriteError(w, http.StatusInternalServerError, "internal_error")
	default:
		writeSession(w, session)
	}
}

// refresh: refresh cookie -> 200 same body as login + rotated cookie | 401 invalid_token + cookie cleared
func (h *HttpsHandler) refresh(w http.ResponseWriter, r *http.Request) {
	session, err := h.svc.Refresh(r.Context(), readRefreshCookie(r), r.UserAgent())
	switch {
	case errors.Is(err, ErrInvalidToken):
		clearRefreshCookie(w)
		plt_http.WriteError(w, http.StatusUnauthorized, "invalid_token")
	case err != nil:
		slog.ErrorContext(r.Context(), "refresh failed", "err", err)
		plt_http.WriteError(w, http.StatusInternalServerError, "internal_error")
	default:
		writeSession(w, session)
	}
}

// logout: refresh cookie -> 204 + cookie cleared. Idempotent: no cookie is also 204.
func (h *HttpsHandler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Logout(r.Context(), readRefreshCookie(r)); err != nil {
		slog.ErrorContext(r.Context(), "logout failed", "err", err)
		plt_http.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func writeSession(w http.ResponseWriter, s Session) {
	if s.RefreshToken != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     refreshCookieName,
			Value:    s.RefreshToken,
			Path:     apiPrefix,
			Expires:  s.RefreshExpiresAt,
			MaxAge:   int(time.Until(s.RefreshExpiresAt).Seconds()),
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		})
	}
	w.Header().Set("Cache-Control", "no-store") // tokens must not be cached by browsers or proxies
	plt_http.WriteJSON(w, http.StatusOK, sessionResponse{
		AccessToken: s.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.AccessTokenTTL.Seconds()),
		UserID:      s.UserID,
	})
}

func readRefreshCookie(r *http.Request) string {
	c, err := r.Cookie(refreshCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// clearRefreshCookie tells the browser to delete the cookie. Path must match the one it was set with.
func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     apiPrefix,
		MaxAge:   -1, // sent as "Max-Age=0": expire now
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

// healthz: liveness probe for compose / load balancer
func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
