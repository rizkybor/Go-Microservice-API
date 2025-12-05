package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"example.com/jcdservice/internal/handlers"
	"example.com/jcdservice/internal/repository"
	"example.com/jcdservice/internal/service"
	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment.
type Config struct {
	Port        string
	JwtSecret   string
	PostgresDSN string
	Seed        bool
}

// PostgresConnString returns the DSN for Postgres (keeps compatibility with original code).
func (c *Config) PostgresConnString() string {
	return c.PostgresDSN
}

// loadConfig reads required configuration from environment (uses .env when present).
func loadConfig() (*Config, error) {
	// Load .env if present (non-fatal)
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwt := os.Getenv("JWT_SECRET")
	if jwt == "" {
		jwt = "changeme" // default, but require a real secret in production
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = ""
	}

	seed := false
	if v := os.Getenv("SEED"); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err == nil {
			seed = parsed
		}
	}

	return &Config{
		Port:        port,
		JwtSecret:   jwt,
		PostgresDSN: dsn,
		Seed:        seed,
	}, nil
}

func main() {
	// load config
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// init repo (Postgres) and handle error
	repo, err := repository.NewPostgres(cfg.PostgresConnString())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	// ensure repository closed on exit (best-effort)
	defer func() {
		if repo != nil && repo.DB != nil {
			_ = repo.DB.Close()
		}
	}()

	// run migrations
	if err := repo.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// init services
	userSvc := service.NewUserService(repo)
	if cfg.Seed {
		if err := userSvc.SeedDefaultUsers(); err != nil {
			log.Printf("warning: seeding default users failed: %v", err)
		}
	}

	productSvc := service.NewProductService(repo)

	// init handlers (API uses Gin). NOTE: NewAPI now requires jwtSecret.
	api := handlers.NewAPI(userSvc, productSvc, cfg.JwtSecret)
	ph := handlers.NewProductHandler(productSvc)

	// build router (Gin engine)
	router := handlers.NewRouter(api, ph)

	// prepare server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// start server in goroutine
	go func() {
		log.Printf("starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutdown signal received, shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server stopped gracefully")
}
