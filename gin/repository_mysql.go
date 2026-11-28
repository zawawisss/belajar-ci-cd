package main

import (
	"context"
	"database/sql"
	"errors"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type mysqlRepository struct {
	db *sql.DB
}

func newMysqlRepository() (*mysqlRepository, error) {
	mysqlEnv := os.Getenv("MYSQL_URL")
	db, err := sql.Open("mysql", mysqlEnv)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return &mysqlRepository{db: db}, nil
}

func (r *mysqlRepository) Semua(page, take int) ([]Document, error) {
	query := "select * from dokumen order by id limit ? offset ?"
	offset := (page - 1) * take
	rows, err := r.db.Query(query, take, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := []Document{}
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.Judul, &d.Tahun); err != nil {
			return nil, err
		}
		hasil = append(hasil, d)
	}
	return hasil, rows.Err()
}

func (r *mysqlRepository) cariID(id string) (Document, error) {
	var d Document
	query := "select * from dokumen where id = ?"
	err := r.db.QueryRow(query, id).Scan(&d.ID, &d.Judul, &d.Tahun)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrTidakDitemukan
	}
	if err != nil {
		return Document{}, err
	}
	return d, nil
}

func (r *mysqlRepository) simpanDenganLog(d Document, aksi string) error {
	tx, err := r.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := "insert into dokumen (id, judul, tahun) values (?,?,?)"
	if _, err := tx.Exec(query, d.ID, d.Judul, d.Tahun); err != nil {
		return err
	}
	query = "insert into log_dokumen (dokumen_id, aksi) values (?,?)"
	if _, err := tx.Exec(query, d.ID, aksi); err != nil {
		return err
	}
	return tx.Commit()
}
