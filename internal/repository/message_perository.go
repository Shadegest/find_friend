package repository

import (
	"context"
	"match-me/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) GetMessages(
	ctx context.Context,
	chatID int,
	limit int,
	offset int,
) ([]domain.Message, error) {

	query := `
	SELECT id, chat_id, sender_id, content, created_at, is_read
	FROM messages
	WHERE chat_id=$1
	ORDER BY created_at ASC
	LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, chatID, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	msgs := make([]domain.Message, 0)

	for rows.Next() {

		var m domain.Message

		err := rows.Scan(
			&m.ID,
			&m.ChatID,
			&m.SenderID,
			&m.Content,
			&m.CreatedAt,
			&m.IsRead,
		)

		if err != nil {
			return nil, err
		}

		msgs = append(msgs, m)
	}

	return msgs, nil
}

func (r *MessageRepository) Create(
	ctx context.Context,
	msg *domain.Message,
) error {

	query := `
	INSERT INTO messages (chat_id, sender_id, content)
	VALUES ($1, $2, $3)
	RETURNING id, chat_id, sender_id, content, created_at, is_read
	`

	err := r.db.QueryRow(
		ctx,
		query,
		msg.ChatID,
		msg.SenderID,
		msg.Content,
	).Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.Content, &msg.CreatedAt, &msg.IsRead)

	return err
}

func (r *MessageRepository) MarkChatRead(
	ctx context.Context,
	chatID int,
	userID int,
) error {

	query := `
	UPDATE messages
	SET is_read = TRUE
	WHERE chat_id = $1
	AND sender_id <> $2
	AND is_read = FALSE
	`

	_, err := r.db.Exec(ctx, query, chatID, userID)
	return err
}
