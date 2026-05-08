package service

import (
	"context"
	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type PreferencesService struct {
	repo *repository.PreferencesRepository
}

func NewPreferencesService(repo *repository.PreferencesRepository) *PreferencesService {
	return &PreferencesService{repo: repo}
}

func (s *PreferencesService) Create(ctx context.Context, p *domain.Preferences) error {
	return s.repo.Create(ctx, p)
}

func (s *PreferencesService) GetByUserID(ctx context.Context, userID int) (*domain.Preferences, error) {
	return s.repo.GetByUserID(ctx, userID)
}
