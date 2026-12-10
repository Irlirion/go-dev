package service_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/service"
	"github.com/stretchr/testify/require"
)

// fakeRepository replaces the storage dependency via order.Repository.
type fakeRepository struct {
	orders []order.Order
	err    error
}

var _ order.Repository = (*fakeRepository)(nil)

func (f *fakeRepository) Create(_ context.Context, o order.Order) (order.Order, error) {
	if f.err != nil {
		return order.Order{}, f.err
	}
	o.ID = int64(len(f.orders) + 1)
	f.orders = append(f.orders, o)
	return o, nil
}

func (f *fakeRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	if f.err != nil {
		return order.Order{}, f.err
	}
	for _, o := range f.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func (f *fakeRepository) List(_ context.Context) ([]order.Order, error) {
	return f.orders, f.err
}

func (f *fakeRepository) Update(_ context.Context, o order.Order) (order.Order, error) {
	if f.err != nil {
		return order.Order{}, f.err
	}
	for i := range f.orders {
		if f.orders[i].ID == o.ID {
			f.orders[i] = o
			return o, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		items   []order.Item
		total   int64
		wantErr error
	}{
		{"valid", []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500}}, 500, nil},
		{"multiple", []order.Item{{Name: "A", Quantity: 2, Price: 100}, {Name: "B", Quantity: 3, Price: 50}}, 350, nil},
		{"empty", nil, 0, order.ErrInvalidOrder},
		{"empty name", []order.Item{{Name: "", Quantity: 1, Price: 1}}, 0, order.ErrInvalidOrder},
		{"blank name", []order.Item{{Name: "  ", Quantity: 1, Price: 1}}, 0, order.ErrInvalidOrder},
		{"zero quantity", []order.Item{{Name: "A", Quantity: 0, Price: 1}}, 0, order.ErrInvalidOrder},
		{"negative quantity", []order.Item{{Name: "A", Quantity: -1, Price: 1}}, 0, order.ErrInvalidOrder},
		{"zero price", []order.Item{{Name: "A", Quantity: 1, Price: 0}}, 0, order.ErrInvalidOrder},
		{"negative price", []order.Item{{Name: "A", Quantity: 1, Price: -1}}, 0, order.ErrInvalidOrder},
		{"overflow", []order.Item{{Name: "A", Quantity: 2, Price: math.MaxInt64}}, 0, order.ErrInvalidOrder},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRepository{}
			s := service.NewOrderService(f)
			got, err := s.Create(context.Background(), order.CreateOrderInput{Items: tt.items})
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, f.orders)
				return
			}
			require.NoError(t, err)
			require.EqualValues(t, 1, got.ID)
			require.Equal(t, tt.total, got.TotalPrice)
			require.Equal(t, tt.items, got.Items)
			require.Equal(t, order.StatusNew, got.Status)
			require.False(t, got.CreatedAt.IsZero())
			require.Equal(t, []order.StatusChange{{Status: order.StatusNew, ChangedAt: got.CreatedAt}}, got.History)
			require.Len(t, f.orders, 1)
		})
	}
}

func TestGetAndList(t *testing.T) {
	ctx := context.Background()
	f := &fakeRepository{orders: []order.Order{{ID: 1}, {ID: 2}}}
	s := service.NewOrderService(f)
	for _, tt := range []struct {
		id  int64
		err error
	}{{1, nil}, {3, order.ErrOrderNotFound}} {
		got, err := s.GetByID(ctx, tt.id)
		if tt.err != nil {
			require.ErrorIs(t, err, tt.err)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.id, got.ID)
		}
	}
	got, err := s.List(ctx)
	require.NoError(t, err)
	require.Equal(t, f.orders, got)
}

func TestTransitions(t *testing.T) {
	statuses := []order.Status{order.StatusNew, order.StatusProcessing, order.StatusCompleted, order.StatusCancelled}
	allowed := map[[2]order.Status]bool{
		{order.StatusNew, order.StatusProcessing}:       true,
		{order.StatusNew, order.StatusCancelled}:        true,
		{order.StatusProcessing, order.StatusCompleted}: true,
		{order.StatusProcessing, order.StatusCancelled}: true,
	}
	for _, from := range statuses {
		for _, to := range statuses {
			t.Run(string(from)+"_to_"+string(to), func(t *testing.T) {
				ctx := context.Background()
				initial := time.Now().UTC().Add(-time.Second)
				f := &fakeRepository{orders: []order.Order{{ID: 1, Status: from,
					History: []order.StatusChange{{Status: from, ChangedAt: initial}}}}}
				s := service.NewOrderService(f)
				got, err := s.UpdateStatus(ctx, 1, to)
				if !allowed[[2]order.Status{from, to}] {
					require.ErrorIs(t, err, order.ErrInvalidStatusTransition)
					require.Equal(t, from, f.orders[0].Status)
					require.Len(t, f.orders[0].History, 1)
					return
				}
				require.NoError(t, err)
				require.Equal(t, to, got.Status)
				require.Len(t, got.History, 2)
				require.Equal(t, to, got.History[1].Status)
				require.False(t, got.History[1].ChangedAt.Before(initial))
				require.Equal(t, got, f.orders[0])
			})
		}
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	s := service.NewOrderService(&fakeRepository{})
	o, err := s.Create(ctx, order.CreateOrderInput{Items: []order.Item{{Name: "A", Quantity: 1, Price: 1}}})
	require.NoError(t, err)
	for _, status := range []order.Status{order.StatusProcessing, order.StatusCompleted} {
		_, err := s.UpdateStatus(ctx, o.ID, status)
		require.NoError(t, err)
	}
	history, err := s.History(ctx, o.ID)
	require.NoError(t, err)
	require.Len(t, history, 3)
	for i, status := range []order.Status{order.StatusNew, order.StatusProcessing, order.StatusCompleted} {
		require.Equal(t, status, history[i].Status)
		if i > 0 {
			require.False(t, history[i].ChangedAt.Before(history[i-1].ChangedAt))
		}
	}
	_, err = s.History(ctx, 99)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
	_, err = s.UpdateStatus(ctx, 99, order.StatusProcessing)
	require.ErrorIs(t, err, order.ErrOrderNotFound)
	_, err = s.UpdateStatus(ctx, o.ID, "unknown")
	require.ErrorIs(t, err, order.ErrInvalidStatus)
}

func TestRepositoryError(t *testing.T) {
	ctx := context.Background()
	want := errors.New("storage failed")
	s := service.NewOrderService(&fakeRepository{err: want})
	_, err := s.Create(ctx, order.CreateOrderInput{Items: []order.Item{{Name: "A", Quantity: 1, Price: 1}}})
	require.ErrorIs(t, err, want)
	_, err = s.List(ctx)
	require.ErrorIs(t, err, want)
}
