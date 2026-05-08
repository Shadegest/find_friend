package repository

import (
	"context"
	"match-me/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	db *pgxpool.Pool
}

func NewChatRepository(db *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) GetOrCreate(
	ctx context.Context,
	user1 int,
	user2 int,
) (*domain.Chat, error) {

	query := `
	INSERT INTO chats (user1_id, user2_id)
	VALUES ($1, $2)
	ON CONFLICT (
		LEAST(user1_id, user2_id),
		GREATEST(user1_id, user2_id)
	)
	DO UPDATE SET user1_id = chats.user1_id
	RETURNING id, user1_id, user2_id, created_at
	`
	//do update set used to not change anything, but allows to use RETURNING. On conflict least greates allow to create unique index
	row := r.db.QueryRow(ctx, query, user1, user2)

	var chat domain.Chat

	err := row.Scan( //write data from query into variables
		&chat.ID,
		&chat.User1ID,
		&chat.User2ID,
		&chat.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func (r *ChatRepository) GetUserChats(
	ctx context.Context,
	userID int,
) ([]domain.Chat, error) {

	query := `
	SELECT c.id, c.user1_id, c.user2_id, c.created_at,
	COUNT(m.id) FILTER (WHERE m.sender_id <> $1 AND m.is_read = FALSE) AS unread_count
	FROM chats c
	LEFT JOIN messages m ON m.chat_id = c.id
	WHERE c.user1_id=$1 OR c.user2_id=$1
	GROUP BY c.id, c.user1_id, c.user2_id, c.created_at
	ORDER BY COALESCE(MAX(m.created_at), c.created_at) DESC
	`
	//desk from new to old
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	chats := make([]domain.Chat, 0)

	for rows.Next() {

		var c domain.Chat

		err := rows.Scan(
			&c.ID,
			&c.User1ID,
			&c.User2ID,
			&c.CreatedAt,
			&c.UnreadCount,
		)

		if err != nil {
			return nil, err
		}

		chats = append(chats, c)
	}

	return chats, nil
}

func (r *ChatRepository) GetByID(ctx context.Context, chatID int) (*domain.Chat, error) {
	query := `
	SELECT id, user1_id, user2_id, created_at
	FROM chats
	WHERE id = $1
	`

	var chat domain.Chat
	err := r.db.QueryRow(ctx, query, chatID).Scan(
		&chat.ID,
		&chat.User1ID,
		&chat.User2ID,
		&chat.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func (r *ChatRepository) IsParticipant(
	ctx context.Context,
	chatID int,
	userID int,
) bool {

	query := `
	SELECT 1
	FROM chats
	WHERE id = $1
	AND (user1_id = $2 OR user2_id = $2)
	LIMIT 1
	`

	var exists int
	err := r.db.QueryRow(ctx, query, chatID, userID).Scan(&exists)

	return err == nil
}
