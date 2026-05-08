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

type ConnectionHandler struct {
	service *service.ConnectionService
}

func NewConnectionHandler(service *service.ConnectionService) *ConnectionHandler {
	return &ConnectionHandler{service: service}
}

func (h *ConnectionHandler) SendRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr, exists := mux.Vars(r)["id"]
	if !exists {
		http.Error(w, "missing target id", http.StatusBadRequest)
		return
	}

	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid target id", http.StatusBadRequest)
		return
	}

	if userID == targetID {
		http.Error(w, "cannot connect to yourself", http.StatusBadRequest)
		return
	}

	err = h.service.SendRequest(ctx, userID, targetID)
	if err != nil {
		log.Println("SendRequest error:", err)

		switch err.Error() {
		case "already connected":
			http.Error(w, err.Error(), http.StatusConflict)

		case "request already pending":
			http.Error(w, err.Error(), http.StatusConflict)

		case "complete your profile before connecting":
			http.Error(w, err.Error(), http.StatusBadRequest)

		case "target profile is incomplete":
			http.Error(w, err.Error(), http.StatusBadRequest)

		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *ConnectionHandler) Accept(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid target id", http.StatusBadRequest)
		return
	}

	if userID == targetID {
		http.Error(w, "invalid action", http.StatusBadRequest)
		return
	}

	err = h.service.Accept(ctx, userID, targetID)
	if err != nil {
		log.Println("Accept error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ConnectionHandler) Reject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid target id", http.StatusBadRequest)
		return
	}

	err = h.service.Reject(ctx, userID, targetID)
	if err != nil {
		log.Println("Reject error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ConnectionHandler) Disconnect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := mux.Vars(r)["id"]
	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "invalid target id", http.StatusBadRequest)
		return
	}

	err = h.service.Disconnect(ctx, userID, targetID)
	if err != nil {
		log.Println("Disconnect error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ConnectionHandler) GetConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ids, err := h.service.GetConnections(ctx, userID)
	if err != nil {
		log.Println("GetConnections error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(ids)
}

func (h *ConnectionHandler) GetIncomingRequests(w http.ResponseWriter, r *http.Request) {
	userIDValue := r.Context().Value("userID")

	userID, ok := userIDValue.(int)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ids, err := h.service.GetIncomingRequests(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(ids)
}
