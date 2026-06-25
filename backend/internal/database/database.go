package database

import (
	"context"
	"visual-novel-platform/backend/pkg/logger"
)

type DB struct {
}

func New() *DB {
	logger.Log.InfoContext(context.Background(), "database connection placeholder")
	return &DB{}
}

func (db *DB) Close() error {
	return nil
}
