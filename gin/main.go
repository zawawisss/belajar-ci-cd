package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
)

var repo DocumentRepository

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("info: .env tidak ditemukan, memakai environment variable")
	}
	fx.New(
		fx.Provide(
			newLogger,
			newHandler,
			newRepository,
			newRouter,
			newServer,
			newRabbitConn,
			newRabbitChannel,
		),
		fx.Invoke(func(*http.Server, *amqp.Channel) {}, newConsumer),
	).Run()
}
