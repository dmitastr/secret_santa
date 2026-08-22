package repository

import (
	"context"
	"fmt"

	"github.com/dmitastr/secret_santa/internal/models/event"
)

type Repo struct {
}

func NewRepo() *Repo {
	return &Repo{}
}

func (repo *Repo) AddEvent(ctx context.Context, e *event.Event) error {
	fmt.Println("Adding event", e)
	return nil
}
