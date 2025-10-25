package main

import (
	"log"
	"net/http"
	"os"
	"todo-hexagonal/adapter"
	"todo-hexagonal/application"

	"github.com/gorilla/mux"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Starting Hexagonal Architecture server on port %s\n", port)

	// Dependency injection (Ports and Adapters pattern)
	// Driven adapter (repository)
	repo := adapter.NewInMemoryTodoRepository()
	// Application core (port implementation)
	service := application.NewTodoAppService(repo)
	// Driving adapter (HTTP)
	httpAdapter := adapter.NewTodoHTTPAdapter(service)

	// Seed initial data
	seedData(service)

	// Setup router
	r := mux.NewRouter()
	r.HandleFunc("/health", httpAdapter.HealthCheck).Methods("GET")
	r.HandleFunc("/todos", httpAdapter.GetAllTodos).Methods("GET")
	r.HandleFunc("/todos/{id}", httpAdapter.GetTodo).Methods("GET")
	r.HandleFunc("/todos", httpAdapter.CreateTodo).Methods("POST")
	r.HandleFunc("/todos/{id}", httpAdapter.UpdateTodo).Methods("PUT")
	r.HandleFunc("/todos/{id}", httpAdapter.DeleteTodo).Methods("DELETE")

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
func seedData(service *application.TodoAppService) {
	service.Create("Go言語を学ぶ")
	service.Create("クリーンアーキテクチャを理解する")

	todo, _ := service.Create("API実装を完了する")
	completed := true
	service.Update(todo.ID, nil, &completed)

	log.Println("Initial data seeded successfully")
}
