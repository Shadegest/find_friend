package repository

import (
	"context"
	"errors"
	"match-me/backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileRepository struct {
	db *pgxpool.Pool
}

func NewProfileRepository(db *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) Create(ctx context.Context, profile *domain.Profile) error {

	query := `
	INSERT INTO profiles
	(user_id, display_name, about_me, profile_picture, city)
	VALUES ($1,$2,$3,$4,$5)

	ON CONFLICT (user_id)
	DO UPDATE SET
	display_name = EXCLUDED.display_name,
	about_me = EXCLUDED.about_me,
	profile_picture = COALESCE(EXCLUDED.profile_picture, profiles.profile_picture),
	city = EXCLUDED.city
	`
	//exclude is used to avoid conflicts, if we already have a display_name we will overwrigt it
	_, err := r.db.Exec(
		ctx,
		query,
		profile.UserID,
		profile.DisplayName,
		profile.AboutMe,
		profile.ProfilePicture,
		profile.City,
	)

	return err
}

func (r *ProfileRepository) GetByUserID(ctx context.Context, userID int) (*domain.Profile, error) {

	query := `
	SELECT user_id, display_name, about_me, profile_picture, city, latitude, longitude, created_at, updated_at
	FROM profiles
	WHERE user_id=$1
	`

	row := r.db.QueryRow(ctx, query, userID) //QueryRow is used for select operations that return a single row

	var profile domain.Profile

	err := row.Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.AboutMe,
		&profile.ProfilePicture,
		&profile.City,
		&profile.Latitude,
		&profile.Longitude,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &profile, nil
}

func (r *ProfileRepository) GetByUserIDs(
	ctx context.Context,
	userIDs []int,
) ([]*domain.Profile, error) {

	query := `
	SELECT
	user_id,
	display_name,
	about_me,
	profile_picture,
	city,
	latitude,
	longitude,
	created_at,
	updated_at
	FROM profiles
	WHERE user_id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*domain.Profile

	for rows.Next() {
		var p domain.Profile

		err := rows.Scan(
			&p.UserID,
			&p.DisplayName,
			&p.AboutMe,
			&p.ProfilePicture,
			&p.City,
			&p.Latitude,
			&p.Longitude,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		profiles = append(profiles, &p)
	}

	return profiles, nil
}

func (r *ProfileRepository) RemoveProfilePicture(ctx context.Context, userID int) error {
	query := `
	UPDATE profiles
	SET profile_picture = NULL
	WHERE user_id = $1
	`

	_, err := r.db.Exec(ctx, query, userID)
	return err
}
