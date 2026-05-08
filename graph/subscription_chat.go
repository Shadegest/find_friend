package graph

import (
	"context"
	"errors"
	"log"
	"match-me/backend/graph/model"
	"strconv"
)

// MessageReceived is the resolver for the messageReceived field.
func (r *subscriptionResolver) MessageReceived(ctx context.Context, chatID string) (<-chan *model.Message, error) {
	log.Println("📡 SUBSCRIPTION START chatID:", chatID)

	userID, err := requireUserID(ctx)
	if err != nil {
		log.Println("❌ requireUserID FAILED:", err)
		return nil, err
	}

	log.Println("✅ SUBSCRIPTION USER:", userID)

	parsedChatID, err := strconv.Atoi(chatID)
	if err != nil {
		return nil, errors.New("invalid chat id")
	}

	messages, err := r.ChatService.SubscribeMessages(ctx, userID, parsedChatID)
	if err != nil {
		return nil, err
	}

	result := make(chan *model.Message, 8)

	go func() {
		defer close(result)

		for {
			select {
			case <-ctx.Done():
				return
			case message, ok := <-messages:
				if !ok {
					return
				}

				select {
				case result <- gqlMessage(message):
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return result, nil
}

// Typing is the resolver for the typing field.
func (r *subscriptionResolver) Typing(ctx context.Context, chatID string) (<-chan *model.TypingEvent, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	parsedChatID, err := strconv.Atoi(chatID)
	if err != nil {
		return nil, errors.New("invalid chat id")
	}

	typingEvents, err := r.ChatService.SubscribeTyping(ctx, userID, parsedChatID)
	if err != nil {
		return nil, err
	}

	result := make(chan *model.TypingEvent, 8)

	go func() {
		defer close(result)

		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-typingEvents:
				if !ok {
					return
				}

				select {
				case result <- gqlTypingEvent(event):
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return result, nil
}
