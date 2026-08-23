package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dmitastr/secret_santa/internal/config"
	"github.com/dmitastr/secret_santa/internal/handlers"
	"github.com/dmitastr/secret_santa/internal/logging"
	"github.com/dmitastr/secret_santa/internal/repository"
	"github.com/dmitastr/secret_santa/internal/service"
	"github.com/go-telegram/bot"
	"github.com/sirupsen/logrus"

	"github.com/joho/godotenv"
)

func main() {
	log := logging.New(logrus.InfoLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := godotenv.Load(".env")
	if err != nil {
		log.WithError(err).Fatal("Error loading .env file")
	}

	token := os.Getenv("TOKEN")
	dbPath := os.Getenv("DB_PATH")
	cfg := &config.Config{
		TgToken: token,
		DBPath:  dbPath,
	}
	santaRepo, err := repository.NewSQLiteDS(ctx, cfg, log)
	if err != nil {
		log.WithError(err).Fatal("Error connecting to SQLite")
	}
	santaService := service.NewService(santaRepo, log)
	santaHandler := handlers.NewHandler(santaService, nil)

	opts := []bot.Option{
		bot.WithCheckInitTimeout(30 * time.Second),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		panic(err)
	}

	log.Info("Bot is now running.  Press CTRL-C to exit.")

	b.RegisterHandler(bot.HandlerTypeMessageText, `/start`, bot.MatchTypeExact, santaHandler.StartHandle)
	b.RegisterHandler(bot.HandlerTypeMessageText, `/add_event`, bot.MatchTypeExact, santaHandler.AddEventHandle)
	b.RegisterHandler(bot.HandlerTypeMessageText, ``, bot.MatchTypePrefix, santaHandler.MessageHandle)

	b.Start(ctx)
}
