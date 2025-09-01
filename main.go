package main

import (
	"fmt"
	"log"
	"net/http"

	"go-tiny-server/config"
	_ "go-tiny-server/docs" // 导入 swagger 文档
	"go-tiny-server/handler"
	"go-tiny-server/model"
	"go-tiny-server/service"

	"github.com/fatih/color"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Go Tiny Server API
// @version         1.0
// @description     A simple Todo and Batch Task management API server.
// @host            localhost:8080
// @BasePath        /

func main() {
	// Load database configuration
	dbConfig := config.LoadDatabaseConfig()

	// Connect to database
	db, err := config.ConnectDatabase(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate tables if they don't exist
	if err := config.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	// Initialize repository and service
	todoRepo := model.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepo)

	// Initialize batch task repository and service
	batchTaskRepo := model.NewBatchTaskRepository(db)
	batchTaskService := service.NewBatchTaskService(batchTaskRepo)

	// Initialize handlers
	todoHandler := handler.NewTodoHandler(todoService)
	batchTaskHandler := handler.NewBatchTaskHandler(batchTaskService)
	healthHandler := handler.NewHealthHandler()

	// Create router
	router := mux.NewRouter()

	// Add CORS middleware
	corsMiddleware := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type"}),
	)
	router.Use(corsMiddleware)

	// Swagger documentation
	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// Define routes
	router.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")

	// Todo routes
	router.HandleFunc("/todos", todoHandler.CreateTodo).Methods("POST")
	router.HandleFunc("/todos", todoHandler.GetAllTodos).Methods("GET")
	router.HandleFunc("/todos/{id}", todoHandler.GetTodo).Methods("GET")
	router.HandleFunc("/todos/{id}", todoHandler.UpdateTodo).Methods("PUT")
	router.HandleFunc("/todos/{id}", todoHandler.DeleteTodo).Methods("DELETE")

	// Batch task routes
	router.HandleFunc("/batch-tasks", batchTaskHandler.CreateBatchTask).Methods("POST")
	router.HandleFunc("/batch-tasks", batchTaskHandler.GetAllBatchTasks).Methods("GET")
	router.HandleFunc("/batch-tasks/{id}", batchTaskHandler.GetBatchTask).Methods("GET")
	router.HandleFunc("/batch-tasks/{id}/execute", batchTaskHandler.ExecuteBatchTask).Methods("POST")
	router.HandleFunc("/batch-tasks/{id}/items", batchTaskHandler.GetBatchTaskItems).Methods("GET")
	router.HandleFunc("/batch-tasks/{id}", batchTaskHandler.DeleteBatchTask).Methods("DELETE")

	// Start server
	port := ":8080"

	// Initialize color printers
	titlePrinter := color.New(color.FgCyan, color.Bold)
	routePrinter := color.New(color.FgGreen)
	infoPrinter := color.New(color.FgYellow)

	titlePrinter.Println("\n=== Todo List Server ===")
	infoPrinter.Printf("Server starting on port: %s\n", port)
	infoPrinter.Printf("Database: %s:%s/%s\n", dbConfig.Host, dbConfig.Port, dbConfig.DBName)
	infoPrinter.Printf("Health check: http://localhost%s/health\n\n", port)

	titlePrinter.Println("Available Routes:")
	err = router.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		for _, method := range methods {
			routePrinter.Printf("  %-6s %s\n", method, path)
		}
		return nil
	})
	if err != nil {
		log.Printf("Error walking routes: %v\n", err)
	}

	fmt.Println() // Add a blank line for better readability
	log.Fatal(http.ListenAndServe(port, router))
}
