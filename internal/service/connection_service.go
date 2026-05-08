package service

import (
	"context"
	"errors"

	"match-me/backend/internal/repository"
)

type ConnectionService struct {
	repo        *repository.ConnectionRepository
	bioRepo     *repository.BioRepository
	profileRepo *repository.ProfileRepository
}

func NewConnectionService(
	repo *repository.ConnectionRepository,
	bioRepo *repository.BioRepository,
	profileRepo *repository.ProfileRepository,
) *ConnectionService {
	return &ConnectionService{
		repo:        repo,
		bioRepo:     bioRepo,
		profileRepo: profileRepo,
	}
}

func (s *ConnectionService) SendRequest(
	ctx context.Context,
	requesterID int,
	receiverID int,
) error {

	if requesterID == receiverID {
		return errors.New("cannot connect to yourself")
	}

	if !s.hasCompleteProfile(ctx, requesterID) {
		return errors.New("complete your profile before connecting")
	}

	if !s.hasCompleteProfile(ctx, receiverID) {
		return errors.New("target profile is incomplete")
	}

	if s.repo.AreConnected(ctx, requesterID, receiverID) {
		return errors.New("already connected")
	}

	if s.repo.HasPendingRequest(ctx, requesterID, receiverID) {
		return errors.New("request already pending")
	}

	return s.repo.SendRequest(ctx, requesterID, receiverID)
}

func (s *ConnectionService) Accept(
	ctx context.Context,
	userID int,
	targetID int,
) error {
	return s.repo.Accept(ctx, userID, targetID)
}

func (s *ConnectionService) Reject(
	ctx context.Context,
	userID int,
	targetID int,
) error {

	return s.repo.Reject(ctx, userID, targetID)
}

func (s *ConnectionService) Disconnect(
	ctx context.Context,
	userID int,
	otherID int,
) error {

	return s.repo.Disconnect(ctx, userID, otherID)
}

func (s *ConnectionService) GetConnections(
	ctx context.Context,
	userID int,
) ([]int, error) {

	return s.repo.GetConnections(ctx, userID)
}

func (s *ConnectionService) GetIncomingRequests(
	ctx context.Context,
	userID int,
) ([]int, error) {

	return s.repo.GetIncomingRequests(ctx, userID)
}

func (s *ConnectionService) hasCompleteProfile(ctx context.Context, userID int) bool {
	bio, err := s.bioRepo.GetByUserID(ctx, userID)
	if err != nil || bio == nil {
		return false
	}

	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil || profile == nil {
		return false
	}

	return profile.DisplayName != "" &&
		profile.City != "" &&
		bio.Music != "" &&
		bio.Food != "" &&
		bio.Hobbies != "" &&
		bio.Personality != "" &&
		bio.Gender != "" &&
		bio.Age > 0
}
