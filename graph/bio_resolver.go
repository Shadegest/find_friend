package graph

import (
	"context"
	"match-me/backend/graph/model"
)

// User is the resolver for the user field.
func (r *bioResolver) User(ctx context.Context, obj *model.Bio) (*model.User, error) {
	return r.userByID(ctx, obj.UserID, false)
}
