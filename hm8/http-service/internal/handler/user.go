package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/intamyuto/http-service/internal/domain"
)

type UserService interface {
	Get(context.Context) ([]domain.User, error)
	GetById(context.Context, string) (domain.User, error)
	Create(context.Context, string, domain.CreateUser) (domain.User, error)
	Update(context.Context, string, domain.User) error
	Delete(context.Context, string) error
}

type Users struct {
	service UserService
}

func NewUsers(service UserService) *Users {
	return &Users{service: service}
}

func (u *Users) List(w http.ResponseWriter, r *http.Request) {
	items, err := u.service.Get(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (u *Users) Get(w http.ResponseWriter, r *http.Request) {
	user, err := u.service.GetById(r.Context(), chi.URLParam(r, "user_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (u *Users) Create(w http.ResponseWriter, r *http.Request) {
	input, ok := readUser(w, r)
	if !ok {
		return
	}

	user, err := u.service.Create(r.Context(), uuid.NewV7().String(), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": user.ID})
}

func (u *Users) Update(w http.ResponseWriter, r *http.Request) {
	input, ok := readUser(w, r)
	if !ok {
		return
	}

	id := chi.URLParam(r, "user_id")
	user := domain.User{ID: id, Name: input.Name, Age: input.Age}
	if err := u.service.Update(r.Context(), id, user); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (u *Users) Delete(w http.ResponseWriter, r *http.Request) {
	if err := u.service.Delete(r.Context(), chi.URLParam(r, "user_id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrUserNotFound) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func readUser(w http.ResponseWriter, r *http.Request) (domain.CreateUser, bool) {
	var input struct {
		Name string `json:"name"`
		Age  *int   `json:"age"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "expected a JSON object with name and age", http.StatusBadRequest)
		return domain.CreateUser{}, false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		http.Error(w, "expected exactly one JSON object", http.StatusBadRequest)
		return domain.CreateUser{}, false
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || input.Age == nil || *input.Age < 0 {
		http.Error(w, "name is required and age must be a non-negative integer", http.StatusBadRequest)
		return domain.CreateUser{}, false
	}

	return domain.CreateUser{Name: name, Age: *input.Age}, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
