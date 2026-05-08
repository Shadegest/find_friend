package graph

import (
	"context"
	"errors"
	"match-me/backend/graph/model"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
	"strconv"
)

// Register is the resolver for the register field.
func (r *mutationResolver) Register(ctx context.Context, email string, password string) (*model.AuthPayload, error) {
	user, err := r.AuthService.Register(ctx, email, password)
	if err != nil {
		return nil, err
	}

	token, err := service.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.AuthPayload{
		ID:    strconv.Itoa(user.ID),
		Token: token,
	}, nil
}

// Logout is the resolver for the logout field.
func (r *mutationResolver) Logout(ctx context.Context) (bool, error) {
	_, err := requireUserID(ctx)
	if err != nil {
		return false, err
	}

	tokenString, ok := ctx.Value("tokenString").(string)
	if !ok || tokenString == "" {
		return false, errors.New("no token in context")
	}

	if !middleware.RevokeTokenFromContext(ctx) {
		return false, errors.New("failed to revoke token")
	}

	return true, nil
}

// Login is the resolver for the login field.
func (r *mutationResolver) Login(ctx context.Context, email string, password string) (*model.AuthPayload, error) {
	user, err := r.AuthService.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}

	token, err := service.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.AuthPayload{
		ID:    strconv.Itoa(user.ID),
		Token: token,
	}, nil
}
