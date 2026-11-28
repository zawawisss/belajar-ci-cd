package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
)

func (h *handler) daftarDokumen(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		sendError(c, http.StatusBadRequest, "page tidak valid", nil)
		return
	}
	take, err := strconv.Atoi(c.DefaultQuery("take", "10"))
	if err != nil || take < 1 || take > 100 {
		sendError(c, http.StatusBadRequest, "take tidak valid", nil)
		return
	}
	data, err := h.repo.Semua(page, take)
	if err != nil {
		sendError(c, http.StatusInternalServerError, "gagal mengambil data", err.Error())
		return
	}
	sendSuccess(c, http.StatusOK, "data berhasil di ambil", data)
}

func (h *handler) simpanDokumen(c *gin.Context) {
	var baru Document
	if err := c.ShouldBindJSON(&baru); err != nil {
		sendError(c, http.StatusBadRequest, "body tidak valid", err.Error())
		return
	}
	if baru.ID == "" {
		sendError(c, http.StatusBadRequest, "id wajib diisi", nil)
		return
	}

	doc, _ := h.repo.cariID(baru.ID)
	if doc.ID == baru.ID {
		sendError(c, http.StatusBadRequest, "dokumen sudah ada", nil)
		return
	}
	err := h.repo.simpanDenganLog(baru, "create")
	if err != nil {
		sendError(c, http.StatusInternalServerError, "gagal simpan document", err.Error())
		return
	}
	payload, err := json.Marshal(baru)
	if err != nil {
		sendError(c, http.StatusInternalServerError, "gagal decode file", err.Error())
		return
	}
	err = h.ch.PublishWithContext(context.Background(), "", "dokumen.created", false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         payload,
		})
	if err != nil {
		sendError(c, http.StatusInternalServerError, "gagal kirim event", err.Error())
		return
	}
	sendSuccess(c, http.StatusOK, "dokumen berhasil disimpan", baru)
}

func (h *handler) detailDokumen(c *gin.Context) {
	var hasil DetailRequest
	if err := c.ShouldBindJSON(&hasil); err != nil {
		sendError(c, http.StatusBadRequest, "id wajib diisi", err.Error())
		return
	}
	d, err := h.repo.cariID(hasil.ID)
	if errors.Is(err, ErrTidakDitemukan) {
		sendError(c, http.StatusNotFound, "dokumen tidak ditemukan", nil)
		return
	}
	if err != nil {
		sendError(c, http.StatusInternalServerError, "gagal mengambil data", err.Error())
		return
	}
	sendSuccess(c, http.StatusOK, "sukses mengambil data", d)
}
