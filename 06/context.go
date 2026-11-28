package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

func cariDokumen(ctx context.Context, id string) (string, error) {
	durasi := time.Duration(2 * time.Second)
	if id == "cepat" {
		durasi = time.Duration(100 * time.Millisecond)
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(durasi):
		return "dokumen-" + id, nil
	}
}

func handlerDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	hasil, err := cariDokumen(ctx, id)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "timeout", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "%s\n", hasil)
}

func handlerBatal(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	fmt.Fprintf(w, "%v\n", ctx.Err())
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /document/{id}", handlerDocument)
	mux.HandleFunc("GET /batal", handlerBatal)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Printf("server error : %v\n", err)
	}
}
