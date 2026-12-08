package core_http_middleware

import (
	"net/http"
	"strings"
)

var corsAllowedMethods = map[string]struct{}{
	http.MethodDelete:  {},
	http.MethodGet:     {},
	http.MethodOptions: {},
	http.MethodPatch:   {},
	http.MethodPost:    {},
}

var corsAllowedHeaders = map[string]struct{}{
	"authorization": {},
	"content-type":  {},
	"x-request-id":  {},
}

func CORS(allowedOrigins ...string) Middleware {
	origins := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		origins[origin] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			if _, ok := origins[origin]; !ok {
				http.Error(w, "origin is not allowed", http.StatusForbidden)
				return
			}

			header := w.Header()
			header.Add("Vary", "Origin")
			header.Set("Access-Control-Allow-Origin", origin)

			if r.Method != http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			header.Add("Vary", "Access-Control-Request-Method")
			header.Add("Vary", "Access-Control-Request-Headers")

			requestedMethod := r.Header.Get("Access-Control-Request-Method")
			if _, ok := corsAllowedMethods[requestedMethod]; !ok {
				http.Error(w, "requested method is not allowed", http.StatusForbidden)
				return
			}

			requestedHeaders := strings.Split(r.Header.Get("Access-Control-Request-Headers"), ",")
			for _, requestedHeader := range requestedHeaders {
				requestedHeader = strings.ToLower(strings.TrimSpace(requestedHeader))
				if requestedHeader == "" {
					continue
				}

				if _, ok := corsAllowedHeaders[requestedHeader]; !ok {
					http.Error(w, "requested header is not allowed", http.StatusForbidden)
					return
				}
			}

			header.Set("Access-Control-Allow-Methods", "DELETE, GET, OPTIONS, PATCH, POST")
			header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			header.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
		})
	}
}
