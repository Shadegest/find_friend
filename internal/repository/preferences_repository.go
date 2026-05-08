package repository

import (
	"context"
	"match-me/backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PreferencesRepository struct {
	db *pgxpool.Pool
}

func NewPreferencesRepository(db *pgxpool.Pool) *PreferencesRepository {
	return &PreferencesRepository{db: db}
}

func (r *PreferencesRepository) Create(ctx context.Context, p *domain.Preferences) error {

	query := `
	INSERT INTO preferences
	(user_id, preferred_music, preferred_food, preferred_hobbies,
	  preferred_personality, preferred_gender, preferred_age_range, max_distance_km)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	ON CONFLICT (user_id)
	DO UPDATE SET
	preferred_music = EXCLUDED.preferred_music,
	preferred_food = EXCLUDED.preferred_food,
	preferred_hobbies = EXCLUDED.preferred_hobbies,
	preferred_personality = EXCLUDED.preferred_personality,
	preferred_gender = EXCLUDED.preferred_gender,
	preferred_age_range = EXCLUDED.preferred_age_range,
	max_distance_km = EXCLUDED.max_distance_km
	`

	_, err := r.db.Exec(
		ctx,
		query,
		p.UserID,
		p.PreferredMusic,
		p.PreferredFood,
		p.PreferredHobbies,
		p.PreferredPersonality,
		p.PreferredGender,
		p.PreferredAgeRange,
		p.MaxDistanceKM,
	)

	return err
}

func (r *PreferencesRepository) GetByUserID(
	ctx context.Context,
	userID int,
) (*domain.Preferences, error) {

	query := `
	SELECT
	user_id,
	preferred_music,
	preferred_food,
	preferred_hobbies,
	preferred_personality,
	preferred_gender,
	preferred_age_range,
	max_distance_km
	FROM preferences
	WHERE user_id = $1
	`

	var p domain.Preferences

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&p.UserID,
		&p.PreferredMusic,
		&p.PreferredFood,
		&p.PreferredHobbies,
		&p.PreferredPersonality,
		&p.PreferredGender,
		&p.PreferredAgeRange,
		&p.MaxDistanceKM,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}
