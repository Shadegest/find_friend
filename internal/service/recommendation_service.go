package service

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type RecommendationService struct {
	repo        *repository.RecommendationRepository
	bioRepo     *repository.BioRepository
	prefRepo    *repository.PreferencesRepository
	profileRepo *repository.ProfileRepository
	userRepo    *repository.UserRepository
}

type scoredCandidate struct {
	ID    int
	Score int
}

type FullUser struct {
	User    *domain.User
	Bio     *domain.Bio
	Profile *domain.Profile
}

func NewRecommendationService(
	repo *repository.RecommendationRepository,
	bioRepo *repository.BioRepository,
	prefRepo *repository.PreferencesRepository,
	profileRepo *repository.ProfileRepository,
	userRepo *repository.UserRepository,
) *RecommendationService {
	return &RecommendationService{
		repo:        repo,
		bioRepo:     bioRepo,
		prefRepo:    prefRepo,
		profileRepo: profileRepo,
		userRepo:    userRepo,
	}
}

func (s *RecommendationService) GetRecommendationsFull(
	ctx context.Context,
	userID int,
) ([]*FullUser, error) {

	ids, err := s.GetRecommendations(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []*FullUser{}, nil
	}

	return s.GetFullUsersByIDs(ctx, ids)
}

func (s *RecommendationService) GetFullUsersByIDs(
	ctx context.Context,
	ids []int,
) ([]*FullUser, error) {
	if len(ids) == 0 {
		return []*FullUser{}, nil
	}

	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	bios, err := s.bioRepo.GetByUserIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	profiles, err := s.profileRepo.GetByUserIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	bioMap := make(map[int]*domain.Bio)
	for _, b := range bios {
		bioMap[b.UserID] = b //allows us to get any id
	}

	profileMap := make(map[int]*domain.Profile)
	for _, p := range profiles {
		profileMap[p.UserID] = p
	}

	userMap := make(map[int]*domain.User)
	for _, u := range users {
		userMap[u.ID] = u
	}
	//create a slice of fullUser with 0 elements, len is capacity which will be filled later
	result := make([]*FullUser, 0, len(ids)) //if we remove first argument nil elements will append

	for _, id := range ids { //if user not found in db
		u := userMap[id]
		if u == nil {
			continue
		}

		result = append(result, &FullUser{
			User:    u,
			Bio:     bioMap[id],
			Profile: profileMap[id],
		})
	}

	return result, nil
}

func (s *RecommendationService) GetRecommendations(
	ctx context.Context,
	userID int,
) ([]int, error) {

	userBio, err := s.bioRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if userBio == nil {
		return []int{}, nil
	}

	prefs, _ := s.prefRepo.GetByUserID(ctx, userID)
	profile, _ := s.profileRepo.GetByUserID(ctx, userID)

	candidates, err := s.repo.GetCandidates(ctx, userID, userBio.Age)
	if err != nil {
		return nil, err
	}

	var scored []scoredCandidate

	for _, c := range candidates {

		score := scoreCandidate(
			userBio,
			&c,
			prefs,
			profile,
		)

		if score > 0 {
			scored = append(scored, scoredCandidate{
				ID:    c.UserID,
				Score: score,
			})
		}
	}

	sort.Slice(scored, func(i, j int) bool { //best candidate go first
		return scored[i].Score > scored[j].Score
	})

	limit := 10
	if len(scored) < 10 {
		limit = len(scored)
	}

	var result []int

	for i := 0; i < limit; i++ {
		result = append(result, scored[i].ID)
	}

	return result, nil
}

// Helper function for case-insensitive string comparison
func compareIgnoreCase(a, b string) bool {
	return strings.ToLower(a) == strings.ToLower(b)
}

func scoreCandidate(
	userBio *domain.Bio,
	candidate *repository.Candidate,
	prefs *domain.Preferences,
	userProfile *domain.Profile,
) int {

	score := 0
	matchCount := 0

	// ========== FILTERS (Hard requirements) ==========

	// AGE FILTER - if preference is set, must match closely
	if prefs != nil && prefs.PreferredAgeRange != nil && *prefs.PreferredAgeRange != "" {
		// Check if age is within reasonable range (assuming age range like "25-35")
		// For now we keep the existing behavior - within ±15 years
		ageDiff := userBio.Age - candidate.Age
		if ageDiff < 0 {
			ageDiff = -ageDiff
		}
		if ageDiff > 15 {
			return 0
		}
	}

	// GENDER FILTER - if preference is set, must match
	if prefs != nil && prefs.PreferredGender != nil && *prefs.PreferredGender != "" {
		if !compareIgnoreCase(*prefs.PreferredGender, candidate.Gender) {
			return 0
		}
		score += 5 // Small bonus for matching filter
	}

	// LOCATION FILTER - if user has location set, check proximity
	hasLocation := userProfile != nil && userProfile.Latitude != nil && userProfile.Longitude != nil

	if hasLocation {
		if candidate.Latitude == nil || candidate.Longitude == nil {
			return 0
		}

		maxDistance := 50
		if prefs != nil && prefs.MaxDistanceKM > 0 {
			maxDistance = prefs.MaxDistanceKM
		}

		distance := distanceKM(
			*userProfile.Latitude,
			*userProfile.Longitude,
			*candidate.Latitude,
			*candidate.Longitude,
		)

		if distance > float64(maxDistance) {
			return 0
		}

		score += proximityScore(distance, float64(maxDistance))
	}

	// ========== BONUS SCORING (Optional preferences) ==========

	// MUSIC - case-insensitive optional match
	if prefs != nil && prefs.PreferredMusic != nil && *prefs.PreferredMusic != "" {
		if compareIgnoreCase(*prefs.PreferredMusic, candidate.Music) {
			score += 12
			matchCount++
		}
	}

	// FOOD - case-insensitive optional match
	if prefs != nil && prefs.PreferredFood != nil && *prefs.PreferredFood != "" {
		if compareIgnoreCase(*prefs.PreferredFood, candidate.Food) {
			score += 10
			matchCount++
		}
	}

	// HOBBIES - case-insensitive optional match
	if prefs != nil && prefs.PreferredHobbies != nil && *prefs.PreferredHobbies != "" {
		if compareIgnoreCase(*prefs.PreferredHobbies, candidate.Hobbies) {
			score += 15
			matchCount++
		}
	}

	// PERSONALITY - case-insensitive optional match
	if prefs != nil && prefs.PreferredPersonality != nil && *prefs.PreferredPersonality != "" {
		if compareIgnoreCase(*prefs.PreferredPersonality, candidate.Personality) {
			score += 10
			matchCount++
		}
	}

	// AGE COMPATIBILITY BONUS (automatic, no preference needed)
	ageDiff := userBio.Age - candidate.Age
	if ageDiff < 0 {
		ageDiff = -ageDiff
	}

	switch {
	case ageDiff <= 2:
		score += 12
	case ageDiff <= 5:
		score += 8
	case ageDiff <= 10:
		score += 4
	}

	// SYNERGY BONUS - matches in multiple categories
	if matchCount >= 2 {
		score += matchCount * 4
	}

	// Minimum score threshold
	if score < 10 {
		return 0
	}

	return score
}

func degreesToRadians(value float64) float64 {
	return value * math.Pi / 180
}

func distanceKM(lat1 float64, lon1 float64, lat2 float64, lon2 float64) float64 {
	const earthRadiusKM = 6371

	dLat := degreesToRadians(lat2 - lat1)
	dLon := degreesToRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degreesToRadians(lat1))*math.Cos(degreesToRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	return earthRadiusKM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func proximityScore(distance float64, maxDistance float64) int {
	if maxDistance <= 0 {
		return 0
	}

	ratio := distance / maxDistance

	switch {
	case ratio <= 0.1:
		return 20
	case ratio <= 0.25:
		return 15
	case ratio <= 0.5:
		return 10
	case ratio <= 0.75:
		return 6
	default:
		return 3
	}
}

func (s *RecommendationService) GetNearbyRecommendations(
	ctx context.Context,
	userID int,
) ([]int, error) {

	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if profile.Latitude == nil || profile.Longitude == nil {
		return nil, errors.New("location not set")
	}

	prefs, err := s.prefRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	maxDistance := 50
	if prefs != nil && prefs.MaxDistanceKM > 0 {
		maxDistance = prefs.MaxDistanceKM
	}

	return s.repo.GetNearbyUsers(
		ctx,
		*profile.Latitude,
		*profile.Longitude,
		maxDistance,
	)
}

func (s *ProfileService) UpdateLocation(
	ctx context.Context,
	userID int,
	lat float64,
	lon float64,
) error {

	return s.repo.UpdateLocation(ctx, userID, lat, lon)
}
