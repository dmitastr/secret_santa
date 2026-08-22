package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/dmitastr/secret_santa/internal/handlers"
	"github.com/dmitastr/secret_santa/internal/repository"
	"github.com/dmitastr/secret_santa/internal/service"
	"github.com/go-telegram/bot"

	"github.com/joho/godotenv"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	token := os.Getenv("TOKEN")
	santaRepo := repository.NewRepo()
	santaService := service.NewService(santaRepo)
	santaHandler := handlers.NewHandler(santaService)

	opts := []bot.Option{
		bot.WithCheckInitTimeout(30 * time.Second),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		panic(err)
	}

	fmt.Println("Bot is now running.  Press CTRL-C to exit.")

	b.RegisterHandler(bot.HandlerTypeMessageText, `/start`, bot.MatchTypeExact, santaHandler.StartHandle)
	b.RegisterHandler(bot.HandlerTypeMessageText, `/add_event`, bot.MatchTypeExact, santaHandler.AddEventHandle)
	b.RegisterHandler(bot.HandlerTypeMessageText, ``, bot.MatchTypePrefix, santaHandler.MessageHandle)

	b.Start(ctx)
}
