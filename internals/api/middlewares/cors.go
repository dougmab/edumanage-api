package middlewares

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

var allowedOrigins []string

func init() {
	allowedStr := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedStr == "" {
		allowedStr = "*"
	}

	allowedOrigins = strings.Split(allowedStr, ",")
	for i := range allowedOrigins {
		allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
	}
	fmt.Println("Allowed Origins:", allowedOrigins)
}

func isOriginAllowed(origin string) bool {
	for _, allowedOrigin := range allowedOrigins {
		if allowedOrigin == origin || allowedOrigin == "*" {
			return true
		}
	}
	return false
}

// Cors is a middleware that handles CORS (Cross-Origin Resource Sharing) settings.
func Cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			http.Error(w, "CORS origin denied", http.StatusForbidden)
		}

		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
