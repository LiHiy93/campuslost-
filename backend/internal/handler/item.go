package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"campuslost/internal/domain"
	"campuslost/internal/repository"
	"campuslost/internal/service"
)

type ItemHandler struct {
	svc *service.ItemService
}

func NewItemHandler(svc *service.ItemService) *ItemHandler {
	return &ItemHandler{svc: svc}
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	items, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get items")
		return
	}
	if items == nil {
		items = []domain.Item{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, err := h.svc.GetByID(r.Context(), id)
	if err == repository.ErrNotFound {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get item")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type        string  `json:"type"`
		Category    string  `json:"category"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Location    string  `json:"location"`
		EventTime   string  `json:"event_time"`
		PhotoFileID *string `json:"photo_file_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Type == "" || body.Category == "" || body.Title == "" || body.Description == "" || body.Location == "" {
		writeError(w, http.StatusBadRequest, "missing required fields")
		return
	}

	eventTime, err := time.Parse(time.RFC3339, body.EventTime)
	if err != nil {
		eventTime = time.Now()
	}

	user := currentUser(r)
	item, err := h.svc.Create(r.Context(), service.CreateItemInput{
		UserID:      user.ID,
		Type:        domain.ItemType(body.Type),
		Category:    body.Category,
		Title:       body.Title,
		Description: body.Description,
		Location:    body.Location,
		EventTime:   eventTime,
		PhotoFileID: body.PhotoFileID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create item")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *ItemHandler) GetMine(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	items, err := h.svc.ListByUserID(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get items")
		return
	}
	if items == nil {
		items = []domain.Item{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ItemHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user := currentUser(r)
	err := h.svc.UpdateStatus(r.Context(), id, user.ID, domain.ItemStatus(body.Status))
	if err == repository.ErrNotFound {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	if err == service.ErrForbidden {
		writeError(w, http.StatusForbidden, "not your item")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
