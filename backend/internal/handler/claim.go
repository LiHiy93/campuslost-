package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"campuslost/internal/domain"
	"campuslost/internal/repository"
	"campuslost/internal/service"
)

type ClaimHandler struct {
	svc *service.ClaimService
}

func NewClaimHandler(svc *service.ClaimService) *ClaimHandler {
	return &ClaimHandler{svc: svc}
}

func (h *ClaimHandler) Create(w http.ResponseWriter, r *http.Request) {
	matchID := chi.URLParam(r, "id")

	var body struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	user := currentUser(r)
	claim, err := h.svc.Create(r.Context(), service.CreateClaimInput{
		MatchID:    matchID,
		ClaimantID: user.ID,
		Message:    body.Message,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create claim")
		return
	}
	writeJSON(w, http.StatusCreated, claim)
}

func (h *ClaimHandler) GetMine(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	claims, err := h.svc.ListByClaimantID(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get claims")
		return
	}
	if claims == nil {
		claims = []domain.Claim{}
	}
	writeJSON(w, http.StatusOK, claims)
}

func (h *ClaimHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user := currentUser(r)
	err := h.svc.UpdateStatus(r.Context(), id, user.ID, domain.ClaimStatus(body.Status))
	if err == repository.ErrNotFound {
		writeError(w, http.StatusNotFound, "claim not found")
		return
	}
	if err == service.ErrForbidden {
		writeError(w, http.StatusForbidden, "not your claim")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
