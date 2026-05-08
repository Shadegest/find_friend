package graph

import (
	"context"
	"match-me/backend/graph/model"
)

// User is the resolver for the user field.
func (r *profileResolver) User(ctx context.Context, obj *model.Profile) (*model.User, error) {
	return r.userByID(ctx, obj.UserID, false)
}
