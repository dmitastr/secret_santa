package repository

import (
	"context"
	"fmt"

	"github.com/dmitastr/secret_santa/internal/models/event"
)

type MemRepo struct {
}

func NewRepo() *MemRepo {
	return &MemRepo{}
}

func (repo *MemRepo) AddEvent(ctx context.Context, e *event.Event) (*event.Event, error) {
	fmt.Println("Adding event", e)
	return nil, nil
}
