package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeRepository struct {
	data []Document
	err  error
}

func (f *fakeRepository) Semua(page, take int) ([]Document, error) {
	return f.data, f.err
}

func (f *fakeRepository) cariID(id string) (Document, error) {
	if f.err != nil {
		return Document{}, f.err
	}
	return f.data[0], nil
}

func (f *fakeRepository) simpanDenganLog(d Document, aksi string) error {
	return f.err
}

func TestDaftarDokumen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&fakeRepository{data: []Document{{ID: "001", Judul: "Uji", Tahun: 2026}}}, nil)

	r := gin.New()
	r.POST("/document/list", h.daftarDokumen)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/document/list?page=1&take=1", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, mau 200", w.Code)
	}
}

func TestDetailDokumen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&fakeRepository{data: []Document{{ID: "001", Judul: "Uji", Tahun: 2026}}}, nil)

	r := gin.New()
	r.POST("/document/detail", h.detailDokumen)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/document/detail", strings.NewReader(`{"id":"001"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, mau 200", w.Code)
	}
}

func TestDetailDokumenTidakDitemukan(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newHandler(&fakeRepository{err: ErrTidakDitemukan}, nil)

	r := gin.New()
	r.POST("/document/detail", h.detailDokumen)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/document/detail", strings.NewReader(`{"id":"99"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestDetailDokumenTanpaToken(t *testing.T) {
	t.Setenv("TOKEN_MIDDLEWARE", "rahasia")
	gin.SetMode(gin.TestMode)
	h := newHandler(&fakeRepository{data: []Document{{ID: "001", Judul: "Uji", Tahun: 2026}}}, nil)

	r := gin.New()
	r.POST("/document/detail", mustToken(), h.detailDokumen)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/document/detail", strings.NewReader(`{"id":"001"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	msg := `{"code":401,"message":"token tidak valid"}`
	if w.Body.String() != msg {
		t.Fatalf("body = %s", w.Body.String())
	}
}
