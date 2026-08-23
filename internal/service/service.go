package service

import (
	"context"
	"fmt"

	"github.com/dmitastr/secret_santa/internal/models/event"
	"github.com/go-telegram/bot/models"
	"github.com/sirupsen/logrus"
)

type stepHandler func(ctx context.Context, userID int64, text string, state *UserState) (StepResult, error)

type Repo interface {
	AddEvent(ctx context.Context, e *event.Event) error
}

type Service struct {
	sessions *Sessions
	steps    map[Step]stepHandler
	repo     Repo
	log      *logrus.Logger
}

func NewService(repo Repo, log *logrus.Logger) *Service {
	s := &Service{sessions: &Sessions{states: make(map[int64]*UserState)}, repo: repo, log: log}
	s.steps = map[Step]stepHandler{
		StepTitle:       s.handleTitleStep,
		StepDescription: s.handleDescriptionStep,
	}
	return s
}

func (s *Service) AddEventStartHandle(ctx context.Context, update *models.Update) (StepResult, error) {
	if update.Message == nil || update.Message.From == nil {
		return StepResult{}, fmt.Errorf("update has no message/sender")
	}
	userID := update.Message.From.ID
	s.sessions.SetState(userID, &UserState{Step: StepTitle})

	return StepResult{Step: StepTitle}, nil
}

func (s *Service) MessageHandle(ctx context.Context, update *models.Update) (StepResult, error) {
	if update.Message == nil || update.Message.From == nil {
		return StepResult{}, fmt.Errorf("update has no message/sender")
	}

	userID := update.Message.From.ID

	state, ok := s.sessions.GetState(userID)
	if !ok {
		return StepResult{Step: StepNone, Text: update.Message.Text}, nil
	}

	return s.addEventStepHandle(ctx, update, state)
}

func (s *Service) addEventStepHandle(ctx context.Context, update *models.Update, state *UserState) (StepResult, error) {
	handler, ok := s.steps[state.Step]
	if !ok {
		return StepResult{Step: StepNone}, fmt.Errorf("invalid step: %d", state.Step)
	}

	userID := update.Message.From.ID
	text := update.Message.Text

	return handler(ctx, userID, text, state)
}

func (s *Service) handleTitleStep(ctx context.Context, userID int64, text string, state *UserState) (StepResult, error) {
	state.Title = text
	state.Step = StepDescription
	s.sessions.SetState(userID, state)
	return StepResult{Step: state.Step}, nil
}

func (s *Service) handleDescriptionStep(ctx context.Context, userID int64, text string, state *UserState) (StepResult, error) {
	state.Description = text

	e := &event.Event{
		Title:   state.Title,
		Text:    state.Description,
		Creator: userID,
	}

	if err := s.repo.AddEvent(ctx, e); err != nil {
		return StepResult{}, fmt.Errorf("add event: %w", err)
	}

	s.sessions.ResetState(userID)
	return StepResult{Event: e}, nil
}
