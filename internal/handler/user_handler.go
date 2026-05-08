package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

type UserResponse struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	ProfilePicture *string `json:"profile_picture,omitempty"`
	Email          *string `json:"email,omitempty"`
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.userService.GetByID(ctx, userID)
	if err != nil {
		log.Println("User Me error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	profile, _ := h.userService.GetVisibleUser(ctx, userID, userID)

	name := user.Email
	var profilePicture *string

	if profile != nil {
		name = profile.DisplayName
		profilePicture = profile.ProfilePicture
	}

	json.NewEncoder(w).Encode(UserResponse{
		ID:             user.ID,
		Name:           name,
		ProfilePicture: profilePicture,
		Email:          &user.Email,
	})
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	viewerID, ok := middleware.GetUserID(ctx)
	if !ok {
		viewerID = 0
	}

	idStr, exists := mux.Vars(r)["id"]
	if !exists {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	profile, err := h.userService.GetVisibleUser(ctx, viewerID, targetID)
	if err != nil {
		log.Println("GetByID error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if profile == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	resp := UserResponse{
		ID:   profile.UserID,
		Name: profile.DisplayName,
	}

	if profile.ProfilePicture != nil {
		resp.ProfilePicture = profile.ProfilePicture
	}

	json.NewEncoder(w).Encode(resp)
}
