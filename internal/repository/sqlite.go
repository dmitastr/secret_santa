package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dmitastr/secret_santa/internal/config"
	"github.com/dmitastr/secret_santa/internal/models/event"
	"github.com/sirupsen/logrus"
)

type SQLiteDS struct {
	db  *sql.DB
	log *logrus.Logger
}

func NewSQLiteDS(ctx context.Context, cfg *config.Config, log *logrus.Logger) (*SQLiteDS, error) {
	db, err := sql.Open("sqlite", cfg.GetDbPath())
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	runner := NewMigrator(db, log)
	if err := runner.Up(ctx); err != nil {
		return nil, err
	}

	return &SQLiteDS{db: db, log: log}, nil
}

func (s *SQLiteDS) AddEvent(ctx context.Context, e *event.Event) error {
	s.log.WithField("event", e).Debug("AddEvent from DS called")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	const query = `
		INSERT INTO events(owner_id,title,description,slug,status,is_closed,created_at) 
		VALUES(?, ?, ?, ?, ?, ?)`

	result, err := s.db.ExecContext(
		ctx,
		query,
		e.Creator,
		e.Title,
		e.Text,
		e.Slug,
		e.Status,
		0,
		e.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted event id: %w", err)
	}
	e.ID = id

	return nil
}
