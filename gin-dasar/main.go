package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Document struct {
	ID    string `json:"id"`
	Judul string `json:"judul"`
	Tahun int    `json:"tahun" binding:"required"`
}

var dokumen = []Document{{ID: "001", Judul: "Dokumen Agunan", Tahun: 2026}}

func daftarDokumen(c *gin.Context) {
	c.JSON(http.StatusOK, dokumen)
}

func simpanDokumen(c *gin.Context) {
	var baru Document
	if err := c.ShouldBindJSON(&baru); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body tidak valid: " + err.Error()})
		return
	}
	if baru.ID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id wajib diisi"})
		return
	}
	dokumen = append(dokumen, baru)
	c.JSON(http.StatusCreated, baru)
}

func main() {
	r := gin.Default()
	r.HandleMethodNotAllowed = true

	r.GET("/dokumen", daftarDokumen)
	r.POST("/dokumen", simpanDokumen)

	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "metode tidak didukung"})
	})

	if err := r.Run(":8081"); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
