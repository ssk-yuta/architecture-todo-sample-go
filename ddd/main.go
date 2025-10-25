package main

import (
	"log"
	"net/http"
	"os"
	"todo-ddd/application"
	"todo-ddd/domain"
	"todo-ddd/infrastructure"
	"todo-ddd/presentation"

	"github.com/gorilla/mux"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	log.Printf("Starting DDD Architecture server on port %s\n", port)

	// Dependency injection
	repo := infrastructure.NewInMemoryTodoRepository()
	appService := application.NewTodoApplicationService(repo)
	controller := presentation.NewTodoController(appService)

	// Seed initial data
	seedData(appService)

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
func seedData(appService *application.TodoApplicationService) {
	cmd1 := application.CreateTodoCommand{Title: "Go言語を学ぶ"}
	appService.CreateTodo(cmd1)

	cmd2 := application.CreateTodoCommand{Title: "クリーンアーキテクチャを理解する"}
	appService.CreateTodo(cmd2)

	cmd3 := application.CreateTodoCommand{Title: "API実装を完了する"}
	todo, _ := appService.CreateTodo(cmd3)

	// Mark the third todo as completed
	completed := true
	todoID, _ := domain.NewTodoID(todo.ID)
	updateCmd := application.UpdateTodoCommand{
		ID:        todoID,
		Completed: &completed,
	}
	appService.UpdateTodo(updateCmd)

	log.Println("Initial data seeded successfully")
}
