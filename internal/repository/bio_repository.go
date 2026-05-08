package repository

import (
	"context"
	"errors"
	"match-me/backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BioRepository struct {
	db *pgxpool.Pool
}

func NewBioRepository(db *pgxpool.Pool) *BioRepository {
	return &BioRepository{db: db}
}

func (r *BioRepository) Create(ctx context.Context, bio *domain.Bio) error {

	query := `
	INSERT INTO bios
	(user_id, music, food, hobbies, personality, gender, age)
	VALUES ($1,$2,$3,$4,$5,$6,$7)

	ON CONFLICT (user_id)
	DO UPDATE SET
	music = EXCLUDED.music,
	food = EXCLUDED.food,
	hobbies = EXCLUDED.hobbies,
	personality = EXCLUDED.personality,
	gender = EXCLUDED.gender,
	age = EXCLUDED.age`

	_, err := r.db.Exec( //exec is used for insert, update, delete operations
		ctx,
		query,
		bio.UserID,
		bio.Music,
		bio.Food,
		bio.Hobbies,
		bio.Personality,
		bio.Gender,
		bio.Age,
	)

	return err
}

func (r *BioRepository) GetByUserID(
	ctx context.Context,
	userID int,
) (*domain.Bio, error) {

	query := `
	SELECT
	user_id,
	music,
	food,
	hobbies,
	personality,
	gender,
	age
	FROM bios
	WHERE user_id = $1
	`

	var bio domain.Bio

	err := r.db.QueryRow(ctx, query, userID).Scan( //query row return only one field, query multiple
		&bio.UserID,
		&bio.Music,
		&bio.Food,
		&bio.Hobbies,
		&bio.Personality,
		&bio.Gender,
		&bio.Age,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &bio, nil
}

func (r *BioRepository) GetByUserIDs(
	ctx context.Context,
	userIDs []int,
) ([]*domain.Bio, error) {

	query := `
	SELECT
	user_id,
	music,
	food,
	hobbies,
	personality,
	gender,
	age
	FROM bios
	WHERE user_id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bios []*domain.Bio

	for rows.Next() {
		var b domain.Bio

		err := rows.Scan(
			&b.UserID,
			&b.Music,
			&b.Food,
			&b.Hobbies,
			&b.Personality,
			&b.Gender,
			&b.Age,
		)
		if err != nil {
			return nil, err
		}

		bios = append(bios, &b)
	}

	return bios, nil
}
