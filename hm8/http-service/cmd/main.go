package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/intamyuto/http-service/internal/handler"
	"github.com/intamyuto/http-service/internal/middleware"
	"github.com/intamyuto/http-service/internal/service"
)

const defaultAddr = ":8080"

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	server := http.Server{
		Addr:    addr,
		Handler: newRouter(service.NewUsers()),
	}

	log.Printf("server is listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func newRouter(usersService handler.UserService) http.Handler {
	mux := chi.NewRouter()

	mux.Use(middleware.RequestId, middleware.AccessLog, chimiddleware.Recoverer)

	mux.Handle("/", handler.RootHandler{})
	mux.HandleFunc("/echo", handler.Echo)

	mux.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	users := handler.NewUsers(usersService)
	mux.Get("/users", users.List)
	mux.Post("/users", users.Create)
	mux.Get("/users/{user_id}", users.Get)
	mux.Put("/users/{user_id}", users.Update)
	mux.Delete("/users/{user_id}", users.Delete)

	return mux
}
