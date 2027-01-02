package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
)

const maxJSONBodyBytes = 4 << 10 // 4 KiB, enough for credentials

// DecodeJSON reads a JSON request body into dst. On failure it writes the
// error response itself and returns false, so the handler only has to return.
// Requiring Content-Type: application/json also blocks plain HTML form posts (CSRF).
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		WriteError(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, http.StatusRequestEntityTooLarge, "body_too_large")
			return false
		}
		WriteError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	if dec.More() {
		WriteError(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json response", "err", err)
	}
}

// WriteError writes {"error": "<code>"}. The code is a stable machine-readable string for the client.
func WriteError(w http.ResponseWriter, status int, code string) {
	WriteJSON(w, status, map[string]string{"error": code})
}
