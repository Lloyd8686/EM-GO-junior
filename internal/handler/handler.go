package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"subscription-aggregator/internal/domain"
	"subscription-aggregator/internal/service"
)

type Service interface {
	Create(ctx context.Context, input service.CreateSubscriptionInput) (domain.Subscription, error)
	GetByID(ctx context.Context, id int64) (domain.Subscription, error)
	Update(ctx context.Context, id int64, input service.UpdateSubscriptionInput) (domain.Subscription, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter service.ListFilter) ([]domain.Subscription, error)
	Total(ctx context.Context, filter service.TotalFilter) (int, error)
}

type Handler struct {
	service Service
	logger  *slog.Logger
}

type errorResponse struct {
	Error string `json:"error"`
}

type totalResponse struct {
	Total int `json:"total"`
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /subscriptions", h.createSubscription)
	mux.HandleFunc("GET /subscriptions", h.listSubscriptions)
	mux.HandleFunc("GET /subscriptions/total", h.totalSubscriptions)
	mux.HandleFunc("GET /subscriptions/{id}", h.getSubscription)
	mux.HandleFunc("PUT /subscriptions/{id}", h.updateSubscription)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.deleteSubscription)
	mux.HandleFunc("GET /swagger.yaml", h.swagger)
	return h.logRequests(mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var input service.CreateSubscriptionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	sub, err := h.service.Create(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, domain.NewSubscriptionResponse(sub))
}

func (h *Handler) getSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, domain.NewSubscriptionResponse(sub))
}

func (h *Handler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var input service.UpdateSubscriptionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	sub, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, domain.NewSubscriptionResponse(sub))
}

func (h *Handler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := parseInt(query.Get("limit"), 50)
	offset := parseInt(query.Get("offset"), 0)
	subs, err := h.service.List(r.Context(), service.ListFilter{
		UserID:      query.Get("user_id"),
		ServiceName: query.Get("service_name"),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := make([]domain.SubscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		response = append(response, domain.NewSubscriptionResponse(sub))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) totalSubscriptions(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	periodStart, err := domain.ParseMonth(query.Get("period_start"))
	if err != nil {
		h.handleError(w, err)
		return
	}
	periodEnd, err := domain.ParseMonth(query.Get("period_end"))
	if err != nil {
		h.handleError(w, err)
		return
	}
	total, err := h.service.Total(r.Context(), service.TotalFilter{
		UserID:      query.Get("user_id"),
		ServiceName: query.Get("service_name"),
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, totalResponse{Total: total})
}

func (h *Handler) swagger(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "docs/swagger.yaml")
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		h.logger.Error("request failed", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *Handler) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		h.logger.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Duration("duration", time.Since(start)),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id must be positive integer")
		return 0, false
	}
	return id, true
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
