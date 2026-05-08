package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type PreferencesHandler struct {
	service *service.PreferencesService
}

type PreferencesPayload struct {
	PreferredMusic       *string `json:"preferred_music"`
	PreferredFood        *string `json:"preferred_food"`
	PreferredHobbies     *string `json:"preferred_hobbies"`
	PreferredPersonality *string `json:"preferred_personality"`
	PreferredGender      *string `json:"preferred_gender"`
	PreferredAgeRange    *string `json:"preferred_age_range"`
	MaxDistanceKM        int     `json:"max_distance_km"`
}

func NewPreferencesHandler(service *service.PreferencesService) *PreferencesHandler {
	return &PreferencesHandler{service: service}
}

func (h *PreferencesHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req PreferencesPayload

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.MaxDistanceKM < 0 {
		http.Error(w, "invalid distance", http.StatusBadRequest)
		return
	}

	prefs := &domain.Preferences{
		UserID:               userID,
		PreferredMusic:       req.PreferredMusic,
		PreferredFood:        req.PreferredFood,
		PreferredHobbies:     req.PreferredHobbies,
		PreferredPersonality: req.PreferredPersonality,
		PreferredGender:      req.PreferredGender,
		PreferredAgeRange:    req.PreferredAgeRange,
		MaxDistanceKM:        req.MaxDistanceKM,
	}

	err := h.service.Create(ctx, prefs)
	if err != nil {
		log.Println("Preferences Create error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preferencesResponse(prefs))
}
func (h *PreferencesHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	prefs, err := h.service.GetByUserID(ctx, userID)
	if err != nil {
		log.Println("GetMe error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if prefs == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(preferencesResponse(prefs))
}

func preferencesResponse(prefs *domain.Preferences) PreferencesPayload {
	return PreferencesPayload{
		PreferredMusic:       prefs.PreferredMusic,
		PreferredFood:        prefs.PreferredFood,
		PreferredHobbies:     prefs.PreferredHobbies,
		PreferredPersonality: prefs.PreferredPersonality,
		PreferredGender:      prefs.PreferredGender,
		PreferredAgeRange:    prefs.PreferredAgeRange,
		MaxDistanceKM:        prefs.MaxDistanceKM,
	}
}
