package handlers

import (
	"context"
	"fmt"

	"github.com/dmitastr/secret_santa/internal/service"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/sirupsen/logrus"
)

var texts = map[service.Step]string{
	service.StepTitle:       "Название события:",
	service.StepDescription: "Описание события:",
}
var errMsg = "Error"

type Service interface {
	AddEventStartHandle(ctx context.Context, update *models.Update) (service.StepResult, error)
	MessageHandle(ctx context.Context, update *models.Update) (service.StepResult, error)
}

type Handler struct {
	santaService Service
	log          *logrus.Logger
}

func NewHandler(santaService Service, log *logrus.Logger) *Handler {
	return &Handler{santaService: santaService, log: log}
}

func (h *Handler) StartHandle(ctx context.Context, b *bot.Bot, update *models.Update) {
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Uuk",
	}); err != nil {
		h.log.WithError(err).Printf("send message to user %d failed: %v", update.Message.From.ID, err)
	}
}

func (h *Handler) AddEventHandle(ctx context.Context, b *bot.Bot, update *models.Update) {
	result, err := h.santaService.AddEventStartHandle(ctx, update)
	var msg string
	if err != nil {
		msg = errMsg + " " + err.Error()
	} else {
		msg = texts[result.Step]
	}
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   msg,
	}); err != nil {
		h.log.WithError(err).Printf("send message to user %d failed: %v", update.Message.From.ID, err)
	}
}

func (h *Handler) MessageHandle(ctx context.Context, b *bot.Bot, update *models.Update) {
	result, err := h.santaService.MessageHandle(ctx, update)

	var msg string
	switch {
	case err != nil:
		msg = errMsg + " " + err.Error()
	case result.Event != nil:
		msg = fmt.Sprintf("Добавлено событие:\n%s\n%s", result.Event.Title, result.Event.Text)
	case result.Step == service.StepNone:
		msg = result.Text
	default:
		msg = texts[result.Step]
	}

	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   msg,
	}); err != nil {
		h.log.WithError(err).Printf("send message to user %d failed: %v", update.Message.From.ID, err)
	}

}
