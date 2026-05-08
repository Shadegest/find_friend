package service

import (
	"context"

	"match-me/backend/internal/repository"
)

type DismissService struct {
	repo *repository.DismissRepository
}

func NewDismissService(
	repo *repository.DismissRepository,
) *DismissService {
	return &DismissService{repo: repo}
}

func (s *DismissService) Dismiss(
	ctx context.Context,
	userID int,
	dismissedUserID int,
) error {

	return s.repo.Create(
		ctx,
		userID,
		dismissedUserID,
	)
}