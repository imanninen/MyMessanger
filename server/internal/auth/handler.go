package auth

import (
	"errors"
	"log/slog"
	"net/http"

	plt_http "server/internal/platform/httpx"
)

const apiPrefix = "/api/v1/auth"

type HttpsHandler struct {
	svc *Service
}

func NewHandler(svc *Service) *HttpsHandler {
	return &HttpsHandler{svc: svc}
}

func (h *HttpsHandler) GetHandlers() []plt_http.HandlerWithApi {
	return []plt_http.HandlerWithApi{
		{ApiPath: "POST " + apiPrefix + "/register", HandlerFunc: h.register},
		{ApiPath: "POST " + apiPrefix + "/login", HandlerFunc: login},
		{ApiPath: "POST " + apiPrefix + "/refresh", HandlerFunc: refresh},
		{ApiPath: "POST " + apiPrefix + "/logout", HandlerFunc: logout},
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

// login: {username, password} -> 200 {access_token, refresh_token, expires_in} | 401
func login(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// refresh: {refresh_token} -> 200 new token pair (old one revoked) | 401
func refresh(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// logout: {refresh_token} -> 204
func logout(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// healthz: liveness probe for compose / load balancer
func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
