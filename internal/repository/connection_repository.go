package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ConnectionRepository struct {
	db *pgxpool.Pool
}

func NewConnectionRepository(db *pgxpool.Pool) *ConnectionRepository {
	return &ConnectionRepository{db: db}
}

func (r *ConnectionRepository) SendRequest(
	ctx context.Context,
	requesterID int,
	receiverID int,
) error {

	query := `
	INSERT INTO connections
	(requester_id, receiver_id, status)
	VALUES ($1,$2, 'PENDING')
	ON CONFLICT DO NOTHING
	`

	_, err := r.db.Exec(ctx, query, requesterID, receiverID)

	return err
}

func (r *ConnectionRepository) Accept(
	ctx context.Context,
	requesterID int,
	receiverID int,
) error {

	query := `
	UPDATE connections
	SET status = 'ACCEPTED'
	WHERE
	(
		(requester_id = $1 AND receiver_id = $2)
		OR
		(requester_id = $2 AND receiver_id = $1)
	)
	AND status = 'PENDING'
	`

	tag, err := r.db.Exec(ctx, query, requesterID, receiverID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("pending connection request not found")
	}

	return nil
}

func (r *ConnectionRepository) Reject(
	ctx context.Context,
	requesterID int,
	receiverID int,
) error {

	query := `
	UPDATE connections
	SET status = 'REJECTED'
	WHERE
	(
		(requester_id = $1 AND receiver_id = $2)
		OR
		(requester_id = $2 AND receiver_id = $1)
	)
	AND status = 'PENDING'
	`

	tag, err := r.db.Exec(ctx, query, requesterID, receiverID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("pending connection request not found")
	}

	return nil
}

func (r *ConnectionRepository) Disconnect(
	ctx context.Context,
	userID int,
	otherID int,
) error {

	query := `
	DELETE FROM connections
	WHERE
	(requester_id = $1 AND receiver_id = $2)
	OR
	(requester_id = $2 AND receiver_id = $1)
	`

	_, err := r.db.Exec(ctx, query, userID, otherID)

	return err
}

func (r *ConnectionRepository) GetConnections(
	ctx context.Context,
	userID int,
) ([]int, error) {

	query := `
	SELECT
	CASE
		WHEN requester_id = $1 THEN receiver_id
		ELSE requester_id
	END
	FROM connections
	WHERE
	(requester_id = $1 OR receiver_id = $1)
	AND status = 'ACCEPTED'
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var ids []int

	for rows.Next() {

		var id int

		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (r *ConnectionRepository) GetIncomingRequests(
	ctx context.Context,
	userID int,
) ([]int, error) {

	query := `
	SELECT requester_id
	FROM connections
	WHERE receiver_id = $1
	AND status = 'PENDING'
	ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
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

func (r *ConnectionRepository) AreConnected(
	ctx context.Context,
	user1 int,
	user2 int,
) bool {

	query := `
	SELECT 1
	FROM connections
	WHERE
	((requester_id = $1 AND receiver_id = $2)
	OR
	(requester_id = $2 AND receiver_id = $1))
	AND status = 'ACCEPTED'
	LIMIT 1
	`

	var exists int

	err := r.db.QueryRow(ctx, query, user1, user2).Scan(&exists)

	return err == nil
}

func (r *ConnectionRepository) HasPendingRequest(
	ctx context.Context,
	user1 int,
	user2 int,
) bool {

	query := `
	SELECT 1
	FROM connections
	WHERE
	((requester_id = $1 AND receiver_id = $2)
	OR
	(requester_id = $2 AND receiver_id = $1))
	AND status = 'PENDING'
	LIMIT 1
	`

	var exists int

	err := r.db.QueryRow(ctx, query, user1, user2).Scan(&exists)

	return err == nil
}
