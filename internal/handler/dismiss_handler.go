package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"match-me/backend/internal/middleware"
	"match-me/backend/internal/service"
)

type DismissHandler struct {
	service *service.DismissService
}

func NewDismissHandler(
	service *service.DismissService,
) *DismissHandler {
	return &DismissHandler{service: service}
}

func (h *DismissHandler) Dismiss(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// auth
	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID <= 0 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// target id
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
		http.Error(w, "cannot dismiss yourself", http.StatusBadRequest)
		return
	}

	err = h.service.Dismiss(ctx, userID, targetID)
	if err != nil {
		log.Println("Dismiss error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
