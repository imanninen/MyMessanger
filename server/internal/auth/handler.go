package auth

import (
	"net/http"

	plt_http "server/internal/platform/httpx"
)

const apiPrefix = "/api/v1/auth"

func GetHandlers() []plt_http.HandlerWithApi {
	return []plt_http.HandlerWithApi{
		{ApiPath: "POST " + apiPrefix + "/register", HandlerFunc: register},
		{ApiPath: "POST " + apiPrefix + "/login", HandlerFunc: login},
		{ApiPath: "POST " + apiPrefix + "/refresh", HandlerFunc: refresh},
		{ApiPath: "POST " + apiPrefix + "/logout", HandlerFunc: logout},
		{ApiPath: "GET /healthz", HandlerFunc: healthz},
	}
}

// register: {username, password} -> 201 {user_id} | 409 taken | 400 invalid
func register(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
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
