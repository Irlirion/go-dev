package service

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"

	"example.com/order-service/internal/order"
)

type OrderService struct {
	repository order.Repository
	mu         sync.Mutex
}

func NewOrderService(repository order.Repository) *OrderService {
	return &OrderService{repository: repository}
}

func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	if len(input.Items) == 0 {
		return order.Order{}, order.ErrInvalidOrder
	}
	var total int64
	items := append([]order.Item(nil), input.Items...)
	for _, item := range items {
		if strings.TrimSpace(item.Name) == "" || item.Quantity <= 0 || item.Price <= 0 {
			return order.Order{}, order.ErrInvalidOrder
		}
		if item.Price > (math.MaxInt64-total)/int64(item.Quantity) {
			return order.Order{}, order.ErrInvalidOrder
		}
		total += item.Price * int64(item.Quantity)
	}
	now := time.Now().UTC()
	return s.repository.Create(ctx, order.Order{
		Items: items, TotalPrice: total, Status: order.StatusNew, CreatedAt: now,
		History: []order.StatusChange{{Status: order.StatusNew, ChangedAt: now}},
	})
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	return s.repository.List(ctx)
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	switch status {
	case order.StatusNew, order.StatusProcessing, order.StatusCompleted, order.StatusCancelled:
	default:
		return order.Order{}, order.ErrInvalidStatus
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	o, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}
	allowed := (o.Status == order.StatusNew && (status == order.StatusProcessing || status == order.StatusCancelled)) ||
		(o.Status == order.StatusProcessing && (status == order.StatusCompleted || status == order.StatusCancelled))
	if !allowed {
		return order.Order{}, order.ErrInvalidStatusTransition
	}
	now := time.Now().UTC()
	if n := len(o.History); n > 0 && now.Before(o.History[n-1].ChangedAt) {
		now = o.History[n-1].ChangedAt
	}
	o.Status = status
	o.History = append(o.History, order.StatusChange{Status: status, ChangedAt: now})
	return s.repository.Update(ctx, o)
}

func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	o, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return o.History, nil
}
