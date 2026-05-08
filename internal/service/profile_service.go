package service

import (
	"context"
	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type ProfileService struct {
	repo *repository.ProfileRepository
}

func NewProfileService(repo *repository.ProfileRepository) *ProfileService {
	return &ProfileService{repo: repo}
}

func (s *ProfileService) Create(ctx context.Context, profile *domain.Profile) error {
	return s.repo.Create(ctx, profile)
}

func (s *ProfileService) GetByUserID(ctx context.Context, userID int) (*domain.Profile, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *ProfileService) RemoveProfilePicture(ctx context.Context, userID int) error {
	return s.repo.RemoveProfilePicture(ctx, userID)
}
