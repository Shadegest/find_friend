package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type RecommendationHandler struct {
	service *service.RecommendationService
}

func NewRecommendationHandler(
	service *service.RecommendationService,
) *RecommendationHandler {
	return &RecommendationHandler{
		service: service,
	}
}

func (h *RecommendationHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ids, err := h.service.GetRecommendations(ctx, userID)
	if err != nil {
		log.Println("Recommendations error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(ids)
}
