package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/order-service/internal/order"
	"github.com/go-chi/chi/v5"
)

type OrderService interface {
	Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error)
	GetByID(ctx context.Context, id int64) (order.Order, error)
	List(ctx context.Context) ([]order.Order, error)
	UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error)
	History(ctx context.Context, id int64) ([]order.StatusChange, error)
}

type Handler struct {
	service OrderService
	logger  *slog.Logger
}

func NewRouter(service OrderService, logger *slog.Logger) http.Handler {
	h := &Handler{service: service, logger: logger}
	r := chi.NewRouter()
	r.Use(requestLoggingMiddleware(logger))
	r.Use(recoveryMiddleware(logger))
	r.Get("/health", h.health)
	r.Post("/api/v1/orders", h.create)
	r.Get("/api/v1/orders", h.list)
	r.Get("/api/v1/orders/{id}", h.get)
	r.Patch("/api/v1/orders/{id}/status", h.update)
	r.Get("/api/v1/orders/{id}/history", h.history)
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusTemporaryRedirect)
	})
	r.Get("/swagger/index.html", swaggerUI)
	r.Get("/swagger/openapi.json", swaggerSpec)
	r.Get("/swagger/assets/*", swaggerAssets.ServeHTTP)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, 404, "NOT_FOUND", "route not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "method not allowed")
	})
	return r
}

// health handles the health check endpoint.
// @Summary Health check
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {object} errorResponse
// @Router /health [get]
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		writeError(w, 400, "INVALID_JSON", "invalid JSON body")
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		writeError(w, 400, "INVALID_JSON", "invalid JSON body")
		return false
	}
	return true
}

func readID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, 400, "INVALID_ID", "invalid order ID")
		return 0, false
	}
	return id, true
}

// create handles the create order endpoint.
// @Summary Create order
// @Produce json
// @Accept json
// @Param body body order.CreateOrderInput true "Order items"
// @Success 201 {object} order.Order
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/orders [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input order.CreateOrderInput
	if !decode(w, r, &input) {
		return
	}
	o, err := h.service.Create(r.Context(), input)
	h.respond(w, r, 201, o, err)
}

// list handles the list orders endpoint.
// @Summary List orders
// @Produce json
// @Success 200 {array} order.Order
// @Failure 500 {object} errorResponse
// @Router /api/v1/orders [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	o, err := h.service.List(r.Context())
	h.respond(w, r, 200, o, err)
}

// get handles the get order endpoint.
// @Summary Get order
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} order.Order
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/orders/{id} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	o, err := h.service.GetByID(r.Context(), id)
	h.respond(w, r, 200, o, err)
}

// update handles the update status endpoint.
// @Summary Update status
// @Produce json
// @Accept json
// @Param id path int true "Order ID"
// @Param body body order.UpdateStatusInput true "New status"
// @Success 200 {object} order.Order
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 409 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/orders/{id}/status [patch]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	var input order.UpdateStatusInput
	if !decode(w, r, &input) {
		return
	}
	o, err := h.service.UpdateStatus(r.Context(), id, input.Status)
	h.respond(w, r, 200, o, err)
}

// history handles the get status history endpoint.
// @Summary Get status history
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {array} order.StatusChange
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /api/v1/orders/{id}/history [get]
func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	history, err := h.service.History(r.Context(), id)
	h.respond(w, r, 200, history, err)
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, status int, value any, err error) {
	switch {
	case err == nil:
		writeJSON(w, status, value)
	case errors.Is(err, order.ErrInvalidOrder):
		writeError(w, 400, "INVALID_ORDER", "invalid order")
	case errors.Is(err, order.ErrInvalidStatus):
		writeError(w, 400, "INVALID_STATUS", "invalid status")
	case errors.Is(err, order.ErrOrderNotFound):
		writeError(w, 404, "ORDER_NOT_FOUND", "order not found")
	case errors.Is(err, order.ErrInvalidStatusTransition):
		writeError(w, 409, "INVALID_STATUS_TRANSITION", "status transition is not allowed")
	default:
		h.logger.Error("internal error", "error", err, "request_id", requestID(r))
		writeError(w, 500, "INTERNAL_ERROR", "internal server error")
	}
}

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: message, Code: code})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
