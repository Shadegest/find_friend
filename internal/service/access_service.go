package service

import (
	"context"

	"match-me/backend/internal/repository"
)

type AccessService struct {
	connRepo       *repository.ConnectionRepository
	recRepo        *repository.RecommendationRepository
	recommendation *RecommendationService
}

func NewAccessService(
	connRepo *repository.ConnectionRepository,
	recRepo *repository.RecommendationRepository,
	recommendation *RecommendationService,
) *AccessService {

	return &AccessService{
		connRepo:       connRepo,
		recRepo:        recRepo,
		recommendation: recommendation,
	}
}

func (s *AccessService) CanViewProfile(
	ctx context.Context,
	viewerID int,
	targetID int,
) bool {

	if viewerID == targetID {
		return true
	}

	if s.connRepo.AreConnected(ctx, viewerID, targetID) {
		return true
	}

	if s.connRepo.HasPendingRequest(ctx, viewerID, targetID) {
		return true
	}

	if s.recommendation != nil {
		ids, err := s.recommendation.GetRecommendations(ctx, viewerID)
		if err == nil {
			for _, id := range ids {
				if id == targetID {
					return true
				}
			}
		}
	}

	return false
}
