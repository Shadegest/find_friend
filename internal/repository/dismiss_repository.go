package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DismissRepository struct {
	db *pgxpool.Pool
}

func NewDismissRepository(db *pgxpool.Pool) *DismissRepository {
	return &DismissRepository{db: db}
}

func (r *DismissRepository) Create(
	ctx context.Context,
	userID int,
	targetID int,
) error {

	query := `
	INSERT INTO dismissed_recommendations (user_id, dismissed_user_id)
	VALUES ($1,$2)
	`

	_, err := r.db.Exec(ctx, query, userID, targetID)

	return err
}