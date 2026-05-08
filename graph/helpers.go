package graph

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"match-me/backend/graph/model"
	"match-me/backend/internal/domain"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

func requireUserID(ctx context.Context) (int, error) {
	userID, ok := middleware.GetUserID(ctx)

	if !ok || userID == 0 {
		return 0, errors.New("unauthorized")
	}

	return userID, nil
}

func userAndTargetID(ctx context.Context, id string) (int, int, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return 0, 0, err
	}

	targetID, err := strconv.Atoi(id)
	if err != nil {
		return 0, 0, errors.New("invalid id")
	}

	return userID, targetID, nil
}

func (r *Resolver) userByID(ctx context.Context, id string, checkAccess bool) (*model.User, error) {
	targetID, err := strconv.Atoi(id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	if checkAccess {
		viewerID, err := requireUserID(ctx)
		if err != nil {
			return nil, err
		}
		if !r.AccessService.CanViewProfile(ctx, viewerID, targetID) {
			return nil, nil
		}
	}

	user, err := r.UserService.GetByID(ctx, targetID)
	if err != nil || user == nil {
		return nil, err
	}

	bio, _ := r.BioService.GetByUserID(ctx, targetID)
	profile, _ := r.ProfileService.GetByUserID(ctx, targetID)

	return gqlUser(&service.FullUser{
		User:    user,
		Bio:     bio,
		Profile: profile,
	}), nil
}

func gqlUsers(fullUsers []*service.FullUser) []*model.User {
	result := make([]*model.User, 0, len(fullUsers))
	for _, fullUser := range fullUsers {
		user := gqlUser(fullUser)
		if user != nil {
			result = append(result, user)
		}
	}

	return result
}

func gqlUser(fullUser *service.FullUser) *model.User {
	if fullUser == nil || fullUser.User == nil {
		return nil
	}

	name := fmt.Sprintf("User %d", fullUser.User.ID)
	if fullUser.Profile != nil && fullUser.Profile.DisplayName != "" {
		name = fullUser.Profile.DisplayName
	}

	return &model.User{
		ID:      strconv.Itoa(fullUser.User.ID),
		Name:    name,
		Bio:     gqlBio(fullUser.Bio),
		Profile: gqlProfile(fullUser.Profile),
	}
}

func gqlBio(bio *domain.Bio) *model.Bio {
	if bio == nil {
		return nil
	}

	age := int32(bio.Age)

	return &model.Bio{
		UserID:      strconv.Itoa(bio.UserID),
		Music:       stringPtr(bio.Music),
		Food:        stringPtr(bio.Food),
		Hobbies:     stringPtr(bio.Hobbies),
		Personality: stringPtr(bio.Personality),
		Gender:      stringPtr(bio.Gender),
		Age:         &age,
	}
}

func gqlProfile(profile *domain.Profile) *model.Profile {
	if profile == nil {
		return nil
	}

	return &model.Profile{
		UserID:         strconv.Itoa(profile.UserID),
		DisplayName:    stringPtr(profile.DisplayName),
		Headline:       stringPtr(profile.DisplayName),
		AboutMe:        profile.AboutMe,
		ProfilePicture: profile.ProfilePicture,
		City:           stringPtr(profile.City),
		Latitude:       profile.Latitude,
		Longitude:      profile.Longitude,
	}
}

func gqlChat(chat domain.Chat) *model.Chat {
	return &model.Chat{
		ID:          strconv.Itoa(chat.ID),
		User1Id:     strconv.Itoa(chat.User1ID),
		User2Id:     strconv.Itoa(chat.User2ID),
		CreatedAt:   chat.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UnreadCount: int32(chat.UnreadCount),
	}
}

func gqlMessage(message domain.Message) *model.Message {
	return &model.Message{
		ID:        strconv.Itoa(message.ID),
		ChatID:    strconv.Itoa(message.ChatID),
		SenderID:  strconv.Itoa(message.SenderID),
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		IsRead:    message.IsRead,
	}
}

func gqlTypingEvent(event service.TypingEvent) *model.TypingEvent {
	return &model.TypingEvent{
		ChatID:   strconv.Itoa(event.ChatID),
		UserID:   strconv.Itoa(event.UserID),
		IsTyping: event.IsTyping,
	}
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func atoiOrZero(value string) int {
	result, _ := strconv.Atoi(value)
	return result
}
