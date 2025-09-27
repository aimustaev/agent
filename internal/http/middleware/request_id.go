package middleware

import "net/http"

const headerRequestID = "X-Request-Id"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rid := r.Header.Get(headerRequestID); rid != "" {
			w.Header().Set(headerRequestID, rid)
		}
		next.ServeHTTP(w, r)
	})
}
