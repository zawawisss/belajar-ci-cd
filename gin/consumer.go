package main

import (
	"context"
	"encoding/json"
	"errors"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func newConsumer(lc fx.Lifecycle, ch *amqp.Channel, logger *zap.Logger) error {
	msg, err := ch.Consume("dokumen.created", "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				for m := range msg {
					if err := prosesEvent(m.Body); err != nil {
						logger.Info("event diterima", zap.ByteString("body", m.Body))
						if err := m.Nack(false, false); err != nil {
							logger.Error("gagal nack", zap.Error(err))
						}
						continue
					}
					if err := m.Ack(false); err != nil {
						logger.Error("gagal ack", zap.Error(err))
					}
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error { return ch.Close() },
	})
	return nil
}

func prosesEvent(body []byte) error {
	var d Document
	if err := json.Unmarshal(body, &d); err != nil {
		return err
	}
	if d.ID == "" {
		return errors.New("id kosong")
	}
	return nil
}
