package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type BioHandler struct {
	service       *service.BioService
	accessService *service.AccessService
}

type BioResponse struct {
	ID          int    `json:"id"`
	Music       string `json:"music"`
	Food        string `json:"food"`
	Hobbies     string `json:"hobbies"`
	Personality string `json:"personality"`
	Gender      string `json:"gender"`
	Age         int    `json:"age"`
}

func NewBioHandler(service *service.BioService, accessService *service.AccessService) *BioHandler {
	return &BioHandler{
		service:       service,
		accessService: accessService,
	}
}

func (h *BioHandler) Create(w http.ResponseWriter, r *http.Request) {

	userID, _ := middleware.GetUserID(r.Context())

	var req struct {
		Music       string `json:"music"`
		Food        string `json:"food"`
		Hobbies     string `json:"hobbies"`
		Personality string `json:"personality"`
		Gender      string `json:"gender"`
		Age         int    `json:"age"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	bio := &domain.Bio{
		UserID:      userID,
		Music:       req.Music,
		Food:        req.Food,
		Hobbies:     req.Hobbies,
		Personality: req.Personality,
		Gender:      req.Gender,
		Age:         req.Age,
	}

	err := h.service.Create(r.Context(), bio)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bioResponse(bio))
}

func (h *BioHandler) GetMe(w http.ResponseWriter, r *http.Request) {

	userID, _ := middleware.GetUserID(r.Context())

	bio, err := h.service.GetByUserID(r.Context(), userID)

	if err != nil || bio == nil {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(bioResponse(bio))
}

func (h *BioHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.GetUserID(r.Context())

	targetID, err := strconv.Atoi(mux.Vars(r)["id"]) //mux.vars returns map with URL parameters, in this case we only return id. Atoi converts string number into int
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}

	if !h.accessService.CanViewProfile(r.Context(), viewerID, targetID) {
		http.Error(w, "not found", 404)
		return
	}

	bio, err := h.service.GetByUserID(r.Context(), targetID)

	if err != nil || bio == nil {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(bioResponse(bio))
}

func (h *BioHandler) Update(w http.ResponseWriter, r *http.Request) {

	userID, _ := middleware.GetUserID(r.Context())

	var req domain.Bio

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.UserID = userID

	err := h.service.Create(r.Context(), &req)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(bioResponse(&req))
}

func bioResponse(bio *domain.Bio) BioResponse {
	return BioResponse{
		ID:          bio.UserID,
		Music:       bio.Music,
		Food:        bio.Food,
		Hobbies:     bio.Hobbies,
		Personality: bio.Personality,
		Gender:      bio.Gender,
		Age:         bio.Age,
	}
}
