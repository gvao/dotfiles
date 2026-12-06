package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	_ "modernc.org/sqlite"

	"github.com/example/go-event-sourcing-todo/internal/infra/commandbus"
	"github.com/example/go-event-sourcing-todo/internal/infra/eventbus"
	"github.com/example/go-event-sourcing-todo/internal/infra/eventstore"
	"github.com/example/go-event-sourcing-todo/internal/infra/projection"
	transporthttp "github.com/example/go-event-sourcing-todo/internal/transport/http"
)

func main() {
	var (
		port   = flag.String("port", "8080", "HTTP server port")
		dbPath = flag.String("db", "data/tasks.db", "SQLite database file path")
	)
	flag.Parse()

	// Ensure database directory exists if not in memory
	if *dbPath != ":memory:" {
		dir := filepath.Dir(*dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}
	}

	// Open SQLite database connection
	// Using modernc.org/sqlite driver (driver name: "sqlite")
	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open SQLite database: %v", err)
	}
	defer db.Close()

	// SQLite performance tuning for concurrent read/write
	db.SetMaxOpenConns(1) // SQLite operates best with 1 writer connection
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize Event Store and run schema migration
	eventStore := eventstore.NewSQLiteEventStore(db)
	if err := eventStore.Migrate(ctx); err != nil {
		log.Fatalf("Failed to run Event Store migrations: %v", err)
	}

	// Initialize Read Model projection repository and run schema migration
	projectionRepo := projection.NewSQLiteRepository(db)
	if err := projectionRepo.Migrate(ctx); err != nil {
		log.Fatalf("Failed to run Projection migrations: %v", err)
	}

	// Initialize asynchronous Event Bus
	eventBus := eventbus.NewChannelEventBus(200, 4)
	eventBus.Start(ctx)
	defer eventBus.Stop()

	// Register Read Model projection handler to the Event Bus
	projectionHandler := projection.NewTaskProjectionHandler(projectionRepo)
	eventBus.Subscribe(projectionHandler)

	// Initialize Domain Repository (bridges Event Store and Event Bus)
	taskRepo := eventstore.NewTaskRepository(eventStore, eventBus)

	// Initialize Command Bus and register Task Command Handlers
	cmdBus := commandbus.NewBus()
	taskCmdHandler := commandbus.NewTaskCommandHandler(taskRepo)
	if err := taskCmdHandler.RegisterHandlers(cmdBus); err != nil {
		log.Fatalf("Failed to register command handlers: %v", err)
	}

	// Initialize HTTP Transport layer
	httpHandler := transporthttp.NewTaskHandler(cmdBus, projectionRepo)
	router := transporthttp.NewRouter(httpHandler)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", *port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Start server in background goroutine
	go func() {
		log.Printf("==================================================")
		log.Printf("  Event Sourcing & CQRS Todo API running on :%s", *port)
		log.Printf("  Database: %s", *dbPath)
		log.Printf("==================================================")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Listen for shutdown signals
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)
	<-stopChan

	log.Println("\nGracefully shutting down server and event bus workers...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	log.Println("Server stopped cleanly.")
}
