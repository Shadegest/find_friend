package graph

import (
	"context"
	"errors"
	"match-me/backend/graph/model"
	"strconv"
)

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*model.User, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	return r.userByID(ctx, strconv.Itoa(userID), false)
}

// Profile is the resolver for the profile field.
func (r *queryResolver) Profile(ctx context.Context, id string) (*model.Profile, error) {
	targetID, err := strconv.Atoi(id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	viewerID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	if !r.AccessService.CanViewProfile(ctx, viewerID, targetID) {
		return nil, nil
	}

	profile, err := r.ProfileService.GetByUserID(ctx, targetID)
	if err != nil {
		return nil, err
	}

	return gqlProfile(profile), nil
}

// User is the resolver for the user field.
func (r *queryResolver) User(ctx context.Context, id string) (*model.User, error) {
	return r.userByID(ctx, id, true)
}

// Bio is the resolver for the bio field.
func (r *queryResolver) Bio(ctx context.Context, id string) (*model.Bio, error) {
	targetID, err := strconv.Atoi(id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	viewerID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	if !r.AccessService.CanViewProfile(ctx, viewerID, targetID) {
		return nil, nil
	}

	bio, err := r.BioService.GetByUserID(ctx, targetID)
	if err != nil {
		return nil, err
	}

	return gqlBio(bio), nil
}

// MyBio is the resolver for the myBio field.
func (r *queryResolver) MyBio(ctx context.Context) (*model.Bio, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	bio, err := r.BioService.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return gqlBio(bio), nil
}

// MyProfile is the resolver for the myProfile field.
func (r *queryResolver) MyProfile(ctx context.Context) (*model.Profile, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	profile, err := r.ProfileService.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return gqlProfile(profile), nil
}
