package graph

import (
	"context"
	"errors"
	"match-me/backend/graph/model"
	"strconv"
)

// SendMessage is the resolver for the sendMessage field.
func (r *mutationResolver) SendMessage(ctx context.Context, userID string, content string) (*model.Message, error) {

	senderID, targetID, err := userAndTargetID(ctx, userID)
	if err != nil {
		return nil, err
	}

	msg, err := r.ChatService.SendMessage(ctx, senderID, targetID, content)
	if err != nil {
		return nil, err
	}

	return gqlMessage(*msg), nil
}

// MarkChatRead is the resolver for the markChatRead field.
func (r *mutationResolver) MarkChatRead(ctx context.Context, chatID string) (bool, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return false, err
	}

	parsedChatID, err := strconv.Atoi(chatID)
	if err != nil {
		return false, errors.New("invalid chat id")
	}

	if err := r.ChatService.MarkChatRead(ctx, userID, parsedChatID); err != nil {
		return false, err
	}

	return true, nil
}

// SendTyping is the resolver for the sendTyping field.
func (r *mutationResolver) SendTyping(ctx context.Context, userID string, isTyping bool) (bool, error) {
	senderID, targetID, err := userAndTargetID(ctx, userID)
	if err != nil {
		return false, err
	}

	_, err = r.ChatService.SendTyping(ctx, senderID, targetID, isTyping)
	return err == nil, err
}
