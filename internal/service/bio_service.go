package service

import (
	"context"
	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type BioService struct {
	repo *repository.BioRepository
}

func NewBioService(repo *repository.BioRepository) *BioService {
	return &BioService{repo: repo}
}

func (s *BioService) GetByUserID(
	ctx context.Context,
	userID int,
) (*domain.Bio, error) {

	return s.repo.GetByUserID(ctx, userID)
}

func (s *BioService) Create(
	ctx context.Context,
	bio *domain.Bio,
) error {

	return s.repo.Create(ctx, bio)
}