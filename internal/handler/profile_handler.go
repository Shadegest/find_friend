package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type ProfileHandler struct {
	service       *service.ProfileService
	accessService *service.AccessService
}

type ProfileResponse struct {
	ID             int      `json:"id"`
	DisplayName    string   `json:"display_name"`
	AboutMe        *string  `json:"about_me,omitempty"`
	ProfilePicture *string  `json:"profile_picture,omitempty"`
	City           string   `json:"city"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
}

func NewProfileHandler(service *service.ProfileService, accessService *service.AccessService) *ProfileHandler {
	return &ProfileHandler{
		service:       service,
		accessService: accessService,
	}
}

func (h *ProfileHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		DisplayName    string  `json:"display_name"`
		AboutMe        *string `json:"about_me"`
		ProfilePicture *string `json:"profile_picture"`
		City           string  `json:"city"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.DisplayName == "" {
		http.Error(w, "display_name is required", http.StatusBadRequest)
		return
	}

	if req.City == "" {
		http.Error(w, "city is required", http.StatusBadRequest)
		return
	}

	if len(req.DisplayName) > 50 {
		http.Error(w, "display_name too long", http.StatusBadRequest)
		return
	}

	if req.AboutMe != nil && len(*req.AboutMe) > 500 {
		http.Error(w, "about_me too long", http.StatusBadRequest)
		return
	}

	profile := &domain.Profile{
		UserID:         userID,
		DisplayName:    req.DisplayName,
		AboutMe:        req.AboutMe,
		ProfilePicture: req.ProfilePicture,
		City:           req.City,
	}

	err := h.service.Create(ctx, profile)
	if err != nil {
		log.Println("Profile Create error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(profileResponse(profile))
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	profile, err := h.service.GetByUserID(r.Context(), userID)
	if err != nil || profile == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(profileResponse(profile))
}

func (h *ProfileHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.GetUserID(r.Context())

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}

	if !h.accessService.CanViewProfile(r.Context(), viewerID, id) {
		http.Error(w, "not found", 404)
		return
	}

	profile, err := h.service.GetByUserID(r.Context(), id)
	if err != nil || profile == nil {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(profileResponse(profile))
}

func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		DisplayName    string  `json:"display_name"`
		AboutMe        *string `json:"about_me"`
		ProfilePicture *string `json:"profile_picture"`
		City           string  `json:"city"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.DisplayName == "" {
		http.Error(w, "display_name is required", http.StatusBadRequest)
		return
	}

	if req.City == "" {
		http.Error(w, "city is required", http.StatusBadRequest)
		return
	}

	profile := &domain.Profile{
		UserID:         userID,
		DisplayName:    req.DisplayName,
		AboutMe:        req.AboutMe,
		ProfilePicture: req.ProfilePicture,
		City:           req.City,
	}

	err := h.service.Create(ctx, profile)
	if err != nil {
		log.Println("Profile Create error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(profileResponse(profile))
}

func (h *ProfileHandler) RemoveProfilePicture(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err := h.service.RemoveProfilePicture(ctx, userID)
	if err != nil {
		log.Println("RemoveProfilePicture error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func profileResponse(profile *domain.Profile) ProfileResponse {
	return ProfileResponse{
		ID:             profile.UserID,
		DisplayName:    profile.DisplayName,
		AboutMe:        profile.AboutMe,
		ProfilePicture: profile.ProfilePicture,
		City:           profile.City,
		Latitude:       profile.Latitude,
		Longitude:      profile.Longitude,
	}
}

func (h *ProfileHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Latitude < -90 || req.Latitude > 90 {
		http.Error(w, "invalid latitude", http.StatusBadRequest)
		return
	}

	if req.Longitude < -180 || req.Longitude > 180 {
		http.Error(w, "invalid longitude", http.StatusBadRequest)
		return
	}

	err := h.service.UpdateLocation(ctx, userID, req.Latitude, req.Longitude)
	if err != nil {
		log.Println("UpdateLocation error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
