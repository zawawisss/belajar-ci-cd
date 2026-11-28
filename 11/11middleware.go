package main

import (
	"context"
	"net/http"
)

type contextkey string

const (
	contextKeyUser        contextkey = "user"
	contextKeyRequestById contextkey = "request_id"
)

type User struct {
	Username string
	Role     string
}

func middlewareAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, _, ok := r.BasicAuth()
		if !ok || username == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		user := User{Username: username, Role: "admin"}
		ctx := context.WithValue(r.Context(), contextKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func middlewareRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = "auto-generated-001"
		}
		ctx := context.WithValue(r.Context(), contextKeyRequestById, requestID)
		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func main() {

}
