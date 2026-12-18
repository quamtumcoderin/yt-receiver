package httpapi

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

func requireBearer(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		scheme, supplied, found := strings.Cut(header, " ")

		if !found || !strings.EqualFold(scheme, "Bearer") {
			unauthorized(w)
			return
		}

		supplied = strings.TrimSpace(supplied)

		if len(supplied) != len(token) {
			unauthorized(w)
			return
		}

		if subtle.ConstantTimeCompare(
			[]byte(supplied),
			[]byte(token),
		) != 1 {
			unauthorized(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")

	writeJSON(w, http.StatusUnauthorized, apiResponse{
		Error: "unauthorized",
	})
}
