package graph

import (
	"context"
)

// DismissRecommendation is the resolver for the dismissRecommendation field.
func (r *mutationResolver) DismissRecommendation(ctx context.Context, id string) (bool, error) {
	userID, targetID, err := userAndTargetID(ctx, id)
	if err != nil {
		return false, err
	}

	return true, r.DismissService.Dismiss(ctx, userID, targetID)
}

// SendConnectionRequest is the resolver for the sendConnectionRequest field.
func (r *mutationResolver) SendConnectionRequest(ctx context.Context, id string) (bool, error) {
	userID, targetID, err := userAndTargetID(ctx, id)
	if err != nil {
		return false, err
	}

	return true, r.ConnectionService.SendRequest(ctx, userID, targetID)
}

// AcceptConnectionRequest is the resolver for the acceptConnectionRequest field.
func (r *mutationResolver) AcceptConnectionRequest(ctx context.Context, id string) (bool, error) {
	userID, targetID, err := userAndTargetID(ctx, id)
	if err != nil {
		return false, err
	}

	return true, r.ConnectionService.Accept(ctx, userID, targetID)
}

// RejectConnectionRequest is the resolver for the rejectConnectionRequest field.
func (r *mutationResolver) RejectConnectionRequest(ctx context.Context, id string) (bool, error) {
	userID, targetID, err := userAndTargetID(ctx, id)
	if err != nil {
		return false, err
	}

	return true, r.ConnectionService.Reject(ctx, userID, targetID)
}

// Disconnect is the resolver for the disconnect field.
func (r *mutationResolver) Disconnect(ctx context.Context, id string) (bool, error) {
	userID, targetID, err := userAndTargetID(ctx, id)
	if err != nil {
		return false, err
	}

	return true, r.ConnectionService.Disconnect(ctx, userID, targetID)
}
