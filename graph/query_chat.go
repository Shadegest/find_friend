package graph

import (
	"context"
	"errors"
	"match-me/backend/graph/model"
	"strconv"
)

// Chats is the resolver for the chats field.
func (r *queryResolver) Chats(ctx context.Context) ([]*model.Chat, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	r.ChatService.TouchOnline(userID)

	chats, err := r.ChatService.GetChats(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]*model.Chat, 0, len(chats))
	for _, chat := range chats {
		result = append(result, gqlChat(chat))
	}

	return result, nil
}

// ChatWithUser is the resolver for the chatWithUser field.
func (r *queryResolver) ChatWithUser(ctx context.Context, userID string) (*model.Chat, error) {
	currentUserID, targetID, err := userAndTargetID(ctx, userID)
	if err != nil {
		return nil, err
	}

	chat, err := r.ChatService.GetOrCreateChat(ctx, currentUserID, targetID)
	if err != nil {
		return nil, err
	}

	return gqlChat(*chat), nil
}

// ChatMessages is the resolver for the chatMessages field.
func (r *queryResolver) ChatMessages(ctx context.Context, chatID string, limit *int32, offset *int32) ([]*model.Message, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	parsedChatID, err := strconv.Atoi(chatID)
	if err != nil {
		return nil, errors.New("invalid chat id")
	}

	messageLimit := 50
	if limit != nil && *limit > 0 && *limit <= 50 {
		messageLimit = int(*limit)
	}

	messageOffset := 0
	if offset != nil && *offset >= 0 {
		messageOffset = int(*offset)
	}

	messages, err := r.ChatService.GetMessages(ctx, userID, parsedChatID, messageLimit, messageOffset)
	if err != nil {
		return nil, err
	}

	result := make([]*model.Message, 0, len(messages))
	for _, msg := range messages {
		result = append(result, gqlMessage(msg))
	}

	return result, nil
}

// Online is the resolver for the online field.
func (r *queryResolver) Online(ctx context.Context, userID string) (bool, error) {
	if _, err := requireUserID(ctx); err != nil {
		return false, err
	}

	parsedID, err := strconv.Atoi(userID)
	if err != nil {
		return false, errors.New("invalid user id")
	}

	return r.ChatService.IsOnline(parsedID), nil
}
