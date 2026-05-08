package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RecommendationRepository struct {
	db *pgxpool.Pool
}

type Candidate struct {
	UserID      int
	Music       string
	Food        string
	Hobbies     string
	Personality string
	Gender      string
	Age         int
	City        string
	Latitude    *float64
	Longitude   *float64
}

func NewRecommendationRepository(db *pgxpool.Pool) *RecommendationRepository {
	return &RecommendationRepository{db: db}
}

func (r *RecommendationRepository) GetCandidates(
	ctx context.Context,
	userID int,
	userAge int,
) ([]Candidate, error) {

	query := `
	SELECT 
		u.id,
		b.music,
		b.food,
		b.hobbies,
		b.personality,
		b.gender,
		b.age,
		p.city,
		p.latitude,
		p.longitude
	FROM users u
	JOIN bios b ON b.user_id = u.id
	JOIN profiles p ON p.user_id = u.id
	WHERE u.id != $1
	AND ABS(b.age - $2) <= 15
	AND NOT EXISTS (
	SELECT 1
	FROM dismissed_recommendations d
	WHERE d.user_id = $1
	AND d.dismissed_user_id = u.id
)

	LIMIT 200
	`

	rows, err := r.db.Query(ctx, query, userID, userAge)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var candidates []Candidate

	for rows.Next() {

		var c Candidate

		err := rows.Scan(
			&c.UserID,
			&c.Music,
			&c.Food,
			&c.Hobbies,
			&c.Personality,
			&c.Gender,
			&c.Age,
			&c.City,
			&c.Latitude,
			&c.Longitude,
		)

		if err != nil {
			return nil, err
		}

		candidates = append(candidates, c)
	}

	return candidates, nil
}

func (r *RecommendationRepository) GetNearbyUsers(
	ctx context.Context,
	lat float64,
	lon float64,
	radius int,
) ([]int, error) {

	query := `
	SELECT user_id
	FROM profiles
	WHERE latitude BETWEEN $1 - $3/111 AND $1 + $3/111
	AND longitude BETWEEN $2 - $3 / (111 * cos(radians($1)))
    AND $2 + $3 / (111 * cos(radians($1)))
	AND (
		6371 * acos(
			cos(radians($1)) *
			cos(radians(latitude)) *
			cos(radians(longitude) - radians($2)) +
			sin(radians($1)) *
			sin(radians(latitude))
		)
	) < $3
	`
	//1* radius 111 kilometers, 6371 earth radius
	rows, err := r.db.Query(ctx, query, lat, lon, radius)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var ids []int

	for rows.Next() {

		var id int

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (r *ProfileRepository) UpdateLocation(
	ctx context.Context,
	userID int,
	lat float64,
	lon float64,
) error {

	query := `
	UPDATE profiles
	SET latitude = $1,
	    longitude = $2
	WHERE user_id = $3
	`

	_, err := r.db.Exec(ctx, query, lat, lon, userID)

	return err
}
