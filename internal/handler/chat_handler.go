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

type ChatHandler struct {
	service *service.ChatService
}

func NewChatHandler(service *service.ChatService) *ChatHandler {
	return &ChatHandler{service: service}
}

func (h *ChatHandler) GetOrCreateChat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if userID == targetID {
		http.Error(w, "cannot chat with yourself", http.StatusBadRequest)
		return
	}

	chat, err := h.service.GetOrCreateChat(ctx, userID, targetID)
	if err != nil {
		log.Println("GetOrCreateChat error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(chat)
}
