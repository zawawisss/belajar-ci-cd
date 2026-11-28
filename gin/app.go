package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type handler struct {
	repo DocumentRepository
	ch   *amqp091.Channel
}

func newHandler(repo DocumentRepository, ch *amqp091.Channel) *handler {
	return &handler{repo: repo, ch: ch}
}

func newLogger() (*zap.Logger, error) {
	return zap.NewProduction()
}

func newRepository() (DocumentRepository, error) {
	return newMysqlRepository()
}

func newRouter(h *handler, logger *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), requestID(), writeTime(logger))
	r.HandleMethodNotAllowed = true

	r.POST("/document/list", h.daftarDokumen)
	r.POST("document/detail", mustToken(), h.detailDokumen)
	r.POST("/document", h.simpanDokumen)

	r.NoMethod(func(ctx *gin.Context) {
		sendError(ctx, http.StatusMethodNotAllowed, "method tidak didukung", nil)
	})
	return r
}

func newServer(lc fx.Lifecycle, r *gin.Engine, logger *zap.Logger) *http.Server {
	srv := &http.Server{Addr: ":8080", Handler: r}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("server berhenti", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
	return srv
}
