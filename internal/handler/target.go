package handler

import (
	"encoding/json"
	"net/http"
	"new-uptime-monitor/internal/dispatcher"
	"new-uptime-monitor/internal/domain"
	"new-uptime-monitor/internal/service"

	"github.com/google/uuid"
)

type TargetHandler struct {
	targetService *service.TargetService
	dispatcher    *dispatcher.Dispatcher
}

func NewTargetHandler(
	targetService *service.TargetService,
	dispatcher *dispatcher.Dispatcher,
) *TargetHandler {
	return &TargetHandler{
		targetService: targetService,
		dispatcher:    dispatcher,
	}
}

type CreateTargetRequest struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Interval int    `json:"interval"`
}

type CreateTargetResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Interval int    `json:"interval"`
	IsActive bool   `json:"is_active"`
}

func (h *TargetHandler) CreateTarget(w http.ResponseWriter, r *http.Request) {
	var req CreateTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	target, err := h.targetService.CreateTarget(r.Context(), req.Name, req.URL, req.Interval)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.dispatcher.AddTarget(target)

	resp := CreateTargetResponse{
		ID:       target.ID.String(),
		Name:     target.Name,
		URL:      target.URL,
		Interval: target.Interval,
		IsActive: target.IsActive,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

type ListTargetsResponse struct {
	Targets []TargetItem `json:"targets"`
}

type TargetItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Interval int    `json:"interval"`
	IsActive bool   `json:"is_active"`
}

func (h *TargetHandler) ListTargets(w http.ResponseWriter, r *http.Request) {
	targets, err := h.targetService.GetTargets(r.Context())
	if err != nil {
		http.Error(w, "Failed to get targets", http.StatusInternalServerError)
		return
	}

	resp := ListTargetsResponse{
		Targets: make([]TargetItem, len(targets)),
	}
	for i, t := range targets {
		resp.Targets[i] = TargetItem{
			ID:       t.ID.String(),
			Name:     t.Name,
			URL:      t.URL,
			Interval: t.Interval,
			IsActive: t.IsActive,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *TargetHandler) DeleteTarget(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.targetService.DeleteTarget(r.Context(), id); err != nil {
		if err == domain.ErrTargetNotFound {
			http.Error(w, "target not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to delete target", http.StatusInternalServerError)
		}
		return
	}

	h.dispatcher.RemoveTarget(id)

	w.WriteHeader(http.StatusNoContent)
}
