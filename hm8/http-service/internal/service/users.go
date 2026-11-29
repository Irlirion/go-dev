package service

import (
	"context"
	"sync"

	"github.com/intamyuto/http-service/internal/domain"
)

type Users struct {
	mu    sync.RWMutex
	items map[string]domain.User
}

func NewUsers() *Users {
	return &Users{items: make(map[string]domain.User)}
}

func (s *Users) Get(_ context.Context) ([]domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.User, 0, len(s.items))
	for _, user := range s.items {
		items = append(items, user)
	}
	return items, nil
}

func (s *Users) GetById(_ context.Context, id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, found := s.items[id]
	if !found {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, nil
}

func (s *Users) Create(_ context.Context, id string, input domain.CreateUser) (domain.User, error) {
	user := domain.User{ID: id, Name: input.Name, Age: input.Age}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[id] = user
	return user, nil
}

func (s *Users) Update(_ context.Context, id string, user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.items[id]; !found {
		return domain.ErrUserNotFound
	}
	user.ID = id
	s.items[id] = user
	return nil
}

func (s *Users) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.items[id]; !found {
		return domain.ErrUserNotFound
	}
	delete(s.items, id)
	return nil
}
