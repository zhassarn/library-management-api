package services

import (
	"context"
	"database/sql"

	"library-management-api/internal/database"
)

type HealthService struct {
	db *sql.DB
}

func NewHealthService(db *sql.DB) *HealthService {
	return &HealthService{db: db}
}

func (s *HealthService) CheckDB(ctx context.Context) error {
	if err := database.Ping(ctx, s.db); err != nil {
		return ErrDatabaseUnavailable
	}
	return nil
}
