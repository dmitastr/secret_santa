package repository

import (
	"database/sql"

	"github.com/sirupsen/logrus"
)

type SQLiteDS struct {
	db  *sql.DB
	log *logrus.Logger
}

func NewSQLiteDS(db *sql.DB, log *logrus.Logger) *SQLiteDS {
	return &SQLiteDS{db: db, log: log}
}
