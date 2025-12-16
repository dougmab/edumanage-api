package middlewares

import (
	"log"
	"net/http"
	"time"
)

// ResponseTimer is a middleware that measures and logs the time taken to process each HTTP request.
func ResponseTimer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		elapsed := time.Since(start)

		log.Printf("Request %s %s took %s", r.Method, r.URL.Path, elapsed)
	})
}
