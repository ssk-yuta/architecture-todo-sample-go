package main

import (
	"log"
	"net/http"
	"os"
	"todo-clean/infrastructure"
	"todo-clean/presentation"
	"todo-clean/usecase"

	"github.com/gorilla/mux"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Starting Clean Architecture server on port %s\n", port)

	// Dependency injection (respecting dependency inversion principle)
	repo := infrastructure.NewInMemoryTodoRepository()
	interactor := usecase.NewTodoInteractor(repo)
	controller := presentation.NewTodoController(interactor)

	// Seed initial data
	seedData(interactor)

	// Setup router
	r := mux.NewRouter()
	r.HandleFunc("/health", controller.HealthCheck).Methods("GET")
	r.HandleFunc("/todos", controller.GetAllTodos).Methods("GET")
	r.HandleFunc("/todos/{id}", controller.GetTodo).Methods("GET")
	r.HandleFunc("/todos", controller.CreateTodo).Methods("POST")
	r.HandleFunc("/todos/{id}", controller.UpdateTodo).Methods("PUT")
	r.HandleFunc("/todos/{id}", controller.DeleteTodo).Methods("DELETE")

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
func seedData(interactor *usecase.TodoInteractor) {
	interactor.Create("Go言語を学ぶ")
	interactor.Create("クリーンアーキテクチャを理解する")

	todo, _ := interactor.Create("API実装を完了する")
	completed := true
	interactor.Update(todo.ID, nil, &completed)

	log.Println("Initial data seeded successfully")
}
