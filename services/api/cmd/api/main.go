package main

import (
	"context"
	"github.com/buildcost/api/internal/config"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/buildcost/api/internal/httpapi"
	"github.com/buildcost/api/internal/storage"
	"github.com/buildcost/api/internal/store"
	"github.com/buildcost/api/internal/store/memory"
	pgstore "github.com/buildcost/api/internal/store/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := config.ValidateProduction(); err != nil {
		logger.Error("unsafe production configuration", "error", err)
		os.Exit(1)
	}

	var repo store.Repository
	var pool *pgxpool.Pool
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		p, err := pgxpool.New(ctx, dsn)
		cancel()
		if err != nil {
			logger.Error("failed connecting to postgres", "error", err)
			os.Exit(1)
		}
		pool = p
		repo = pgstore.New(pool)
		logger.Info("connected to postgres repository")
	} else {
		repo = memory.NewSeeded()
		logger.Info("DATABASE_URL unset; running with pre-seeded 5-city memory repository")
	}
	if pool != nil {
		defer pool.Close()
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	publicURL := os.Getenv("PUBLIC_API_URL")
	if publicURL == "" {
		publicURL = "http://localhost:" + port
	}
	var blobs storage.BlobStore
	if endpoint := os.Getenv("S3_ENDPOINT"); endpoint != "" {
		s3, err := storage.NewS3BlobStore(storage.S3Config{
			Endpoint:  endpoint,
			Bucket:    os.Getenv("S3_BUCKET"),
			Region:    os.Getenv("S3_REGION"),
			AccessKey: os.Getenv("S3_ACCESS_KEY_ID"),
			SecretKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		})
		if err != nil {
			logger.Error("failed initializing bucket storage", "error", err)
			os.Exit(1)
		}
		blobs = s3
		logger.Info("using bucket storage", "bucket", os.Getenv("S3_BUCKET"))
	} else {
		local, err := storage.NewLocalBlobStore(os.Getenv("BLOB_DIR"), publicURL, os.Getenv("STORAGE_SIGNING_SECRET"))
		if err != nil {
			logger.Error("failed initializing blob store", "error", err)
			os.Exit(1)
		}
		blobs = local
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapi.New(repo, blobs, logger),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("buildcost api listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server crashed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("server shutdown complete")
}
