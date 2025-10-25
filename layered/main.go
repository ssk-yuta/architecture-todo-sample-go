package main

import (
	"log"
	"net/http"
	"os"
	"todo-layered/handler"
	"todo-layered/repository"
	"todo-layered/service"

	"github.com/gorilla/mux"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Layered Architecture server on port %s\n", port)

	// Dependency injection
	repo := repository.NewInMemoryTodoRepository()
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	// Seed initial data
	seedData(svc)

	// Setup router
	r := mux.NewRouter()
	r.HandleFunc("/health", h.HealthCheck).Methods("GET")
	r.HandleFunc("/todos", h.GetAllTodos).Methods("GET")
	r.HandleFunc("/todos/{id}", h.GetTodo).Methods("GET")
	r.HandleFunc("/todos", h.CreateTodo).Methods("POST")
	r.HandleFunc("/todos/{id}", h.UpdateTodo).Methods("PUT")
	r.HandleFunc("/todos/{id}", h.DeleteTodo).Methods("DELETE")

	// Apply CORS middleware
	corsHandler := corsMiddleware(r)

	log.Printf("Server started successfully on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, corsHandler))
}

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// seedData populates the repository with initial data
func seedData(svc *service.TodoService) {
	svc.Create("Go言語を学ぶ")
	svc.Create("クリーンアーキテクチャを理解する")

	todo, _ := svc.Create("API実装を完了する")
	completed := true
	svc.Update(todo.ID, nil, &completed)

	log.Println("Initial data seeded successfully")
}
