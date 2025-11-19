package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"content-aggregator-service/config"
	"content-aggregator-service/internal/api/handler"
	"content-aggregator-service/internal/domain"
	"content-aggregator-service/internal/provider"
	"content-aggregator-service/internal/repository/mongodb"
	"content-aggregator-service/internal/service"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	log.Println("Starting Content Aggregator Service...")

	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("MongoDB disconnect error: %v", err)
		}
	}()

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}
	log.Println("MongoDB connected successfully")

	db := client.Database(cfg.MongoDB)

	contentRepo := mongodb.NewContentRepository(db)
	log.Println("Database indexes created")

	scoringService := service.NewScoringService()

	providers := []domain.Provider{
		provider.NewJSONProvider(),
		provider.NewXMLProvider(),
	}
	log.Printf("Loaded %d providers", len(providers))

	contentService := service.NewContentService(contentRepo, scoringService, providers)
	contentHandler := handler.NewContentHandler(contentService)

	workDir, _ := os.Getwd()
	webDir := filepath.Join(workDir, "web")

	log.Printf("Static files directory: %s", webDir)

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		contentHandler.HealthCheck(w, r)
	})

	http.HandleFunc("/api/contents/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		contentHandler.SearchContents(w, r)
	})

	http.HandleFunc("/api/contents/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == "DELETE" {
			contentHandler.ClearContents(w, r)
			return
		}
		contentHandler.GetContent(w, r)
	})

	http.HandleFunc("/api/sync", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		contentHandler.SyncProviders(w, r)
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(webDir, "style.css"))
	})

	http.HandleFunc("/app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(webDir, "app.js"))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	log.Println("Server started successfully!")
	log.Printf("Dashboard: http://localhost:%s", cfg.ServerPort)
	log.Printf("API: http://localhost:%s/api/health", cfg.ServerPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server stopped")
}
