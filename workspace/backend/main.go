package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"todoapp/internal/db"
	"todoapp/internal/todo"
)

func main() {
	database, err := db.Open("file:./todos.db")
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatal(err)
	}

	repo := todo.NewRepo(database)
	svc := todo.NewService(repo)
	h := todo.NewHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Route("/api/todos", func(r chi.Router) {
		r.Mount("/", h.Routes())
	})

	log.Println("API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
