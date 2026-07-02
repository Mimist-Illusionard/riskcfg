package http

import (
	"log"
	"math/rand"
	"net/http"
	"time"
)

const (
	idLength        = 8
	requestIDHeader = "X-Request-ID"
	charset         = "abcdefghijklmnopqrstuvwxyz0123456789"
)

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := generateID()
		w.Header().Add(requestIDHeader, reqID)

		next.ServeHTTP(w, r)

		log.Printf(
			"LOG [%s] %s %s: %s %s\n",
			reqID, r.Method, r.RemoteAddr, r.URL.Path, time.Since(start),
		)
	})
}

func generateID() string {
	b := make([]byte, idLength)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}

	return string(b)
}
