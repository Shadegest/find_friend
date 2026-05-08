package graph

import (
	"context"
	"match-me/backend/graph/model"
)

// Profile is the resolver for the profile field.
func (r *userResolver) Profile(ctx context.Context, obj *model.User) (*model.Profile, error) {
	if obj.Profile != nil {
		return obj.Profile, nil
	}

	profile, err := r.ProfileService.GetByUserID(ctx, atoiOrZero(obj.ID))
	if err != nil {
		return nil, err
	}

	return gqlProfile(profile), nil
}

// Online is the resolver for the online field.
func (r *userResolver) Online(ctx context.Context, obj *model.User) (bool, error) {
	if _, err := requireUserID(ctx); err != nil {
		return false, err
	}

	return false, nil
}

// Bio is the resolver for the bio field.
func (r *userResolver) Bio(ctx context.Context, obj *model.User) (*model.Bio, error) {
	if obj.Bio != nil {
		return obj.Bio, nil
	}

	bio, err := r.BioService.GetByUserID(ctx, atoiOrZero(obj.ID))
	if err != nil {
		return nil, err
	}

	return gqlBio(bio), nil
}
