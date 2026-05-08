package service

import (
	"context"
	"errors"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
	profileRepo *repository.ProfileRepository
	access *AccessService
}

func NewUserService(
	repo *repository.UserRepository,
	profileRepo *repository.ProfileRepository,
	access *AccessService,
) *UserService {

	return &UserService{
		repo: repo,
		profileRepo: profileRepo,
		access: access,
	}
}

func (s *UserService) GetByID(
	ctx context.Context,
	id int,
) (*domain.User, error) {

	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GetVisibleUser(
	ctx context.Context,
	viewerID int,
	targetID int,
) (*domain.Profile, error) {

	if !s.access.CanViewProfile(ctx, viewerID, targetID) {
		return nil, errors.New("not allowed")
	}

	return s.profileRepo.GetByUserID(ctx, targetID)
}