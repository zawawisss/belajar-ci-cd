package main

import (
	"context"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
)

func newRabbitConn(lc fx.Lifecycle) (*amqp.Connection, error) {
	conn, err := amqp.Dial(os.Getenv("RMQ_URL"))
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error { return conn.Close() },
	})
	return conn, nil
}

func newRabbitChannel(conn *amqp.Connection) (*amqp.Channel, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	if _, err := ch.QueueDeclare("dokumen.created.dlq", true, false, false, false, nil); err != nil {
		return nil, err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": "dokumen.created.dlq",
	}

	_, err = ch.QueueDeclare("dokumen.created", true, false, false, false, args)
	if err != nil {
		return nil, err
	}
	return ch, err
}
