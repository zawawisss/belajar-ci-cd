package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrTidakDitemukan = errors.New("dokumen tidak ditemukan")

func ambilDokumen(id string) (string, error) {
	if id == "ada" {
		return "dokumen ada", nil
	}
	return "", fmt.Errorf("ambilDokumen id =%q: %w", id, ErrTidakDitemukan)
}

func layananAmbil(id string) (string, error) {
	hasil, err := ambilDokumen(id)
	if err != nil {
		return "", fmt.Errorf("LayananAmbil: %w", err)
	}
	return hasil, nil
}

func statusHttp(err error) int {
	if errors.Is(err, ErrTidakDitemukan) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

func handlerDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	hasil, err := layananAmbil(id)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "gagal", statusHttp(err))
		return
	}
	fmt.Fprintln(w, hasil)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /document/{id}", handlerDocument)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println(err)
	}
}
