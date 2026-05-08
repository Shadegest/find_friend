package graph

import (
	"context"
	"errors"
	"match-me/backend/graph/model"
	"match-me/backend/internal/domain"
)

// UpdateMyBio is the resolver for the updateMyBio field.
func (r *mutationResolver) UpdateMyBio(ctx context.Context, input model.BioInput) (*model.Bio, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	bio := &domain.Bio{
		UserID:      userID,
		Music:       input.Music,
		Food:        input.Food,
		Hobbies:     input.Hobbies,
		Personality: input.Personality,
		Gender:      input.Gender,
		Age:         int(input.Age),
	}

	if err := r.BioService.Create(ctx, bio); err != nil {
		return nil, err
	}

	return gqlBio(bio), nil
}

// UpdateMyProfile is the resolver for the updateMyProfile field.
func (r *mutationResolver) UpdateMyProfile(ctx context.Context, input model.ProfileInput) (*model.Profile, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	profile := &domain.Profile{
		UserID:         userID,
		DisplayName:    input.DisplayName,
		AboutMe:        input.AboutMe,
		ProfilePicture: input.ProfilePicture,
		City:           input.City,
	}

	if err := r.ProfileService.Create(ctx, profile); err != nil {
		return nil, err
	}

	saved, err := r.ProfileService.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return gqlProfile(saved), nil
}

// UpdateMyLocation is the resolver for the updateMyLocation field.
func (r *mutationResolver) UpdateMyLocation(ctx context.Context, latitude float64, longitude float64) (*model.Profile, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return nil, err
	}

	if latitude < -90 || latitude > 90 {
		return nil, errors.New("invalid latitude")
	}
	if longitude < -180 || longitude > 180 {
		return nil, errors.New("invalid longitude")
	}

	if err := r.ProfileService.UpdateLocation(ctx, userID, latitude, longitude); err != nil {
		return nil, err
	}

	profile, err := r.ProfileService.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return gqlProfile(profile), nil
}

// UpdateMyPreferences is the resolver for the updateMyPreferences field.
func (r *mutationResolver) UpdateMyPreferences(ctx context.Context, input model.PreferencesInput) (bool, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return false, err
	}

	maxDistance := 50
	if input.MaxDistanceKm != nil {
		maxDistance = int(*input.MaxDistanceKm)
	}

	prefs := &domain.Preferences{
		UserID:               userID,
		PreferredMusic:       input.PreferredMusic,
		PreferredFood:        input.PreferredFood,
		PreferredHobbies:     input.PreferredHobbies,
		PreferredPersonality: input.PreferredPersonality,
		PreferredGender:      input.PreferredGender,
		PreferredAgeRange:    input.PreferredAgeRange,
		MaxDistanceKM:        maxDistance,
	}

	return true, r.PreferencesService.Create(ctx, prefs)
}

// RemoveMyProfilePicture is the resolver for the removeMyProfilePicture field.
func (r *mutationResolver) RemoveMyProfilePicture(ctx context.Context) (bool, error) {
	userID, err := requireUserID(ctx)
	if err != nil {
		return false, err
	}

	return true, r.ProfileService.RemoveProfilePicture(ctx, userID)
}
