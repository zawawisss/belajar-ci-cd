package main

import "errors"

var ErrTidakDitemukan = errors.New("dokumen tidak ditemukan")

type DocumentRepository interface {
	Semua(page, take int) ([]Document, error)
	cariID(id string) (Document, error)
	simpanDenganLog(d Document, aksi string) error
}
