package graph

import (
	"context"
	"match-me/backend/graph/model"
)

// Recommendations is the resolver for the recommendations field.
func (r *queryResolver) Recommendations(ctx context.Context) ([]*model.User, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	r.ChatService.TouchOnline(userID)

	fullUsers, err := r.RecommendationService.GetRecommendationsFull(ctx, userID)
	if err != nil {
		return nil, err
	}

	return gqlUsers(fullUsers), nil
}

// Connections is the resolver for the connections field.
func (r *queryResolver) Connections(ctx context.Context) ([]*model.User, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	r.ChatService.TouchOnline(userID)

	ids, err := r.ConnectionService.GetConnections(ctx, userID)
	if err != nil {
		return nil, err
	}

	fullUsers, err := r.RecommendationService.GetFullUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	return gqlUsers(fullUsers), nil
}

// IncomingConnectionRequests is the resolver for the incomingConnectionRequests field.
func (r *queryResolver) IncomingConnectionRequests(ctx context.Context) ([]*model.User, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	r.ChatService.TouchOnline(userID)

	ids, err := r.ConnectionService.GetIncomingRequests(ctx, userID)
	if err != nil {
		return nil, err
	}

	fullUsers, err := r.RecommendationService.GetFullUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	return gqlUsers(fullUsers), nil
}
