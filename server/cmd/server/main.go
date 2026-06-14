package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	assetrepo "github.com/unipe/invest-graph/backend/server/internal/asset/repository"
	assetsvc "github.com/unipe/invest-graph/backend/server/internal/asset/service"
	clustersvc "github.com/unipe/invest-graph/backend/server/internal/cluster/service"
	explrepo "github.com/unipe/invest-graph/backend/server/internal/explanation/repository"
	explsvc "github.com/unipe/invest-graph/backend/server/internal/explanation/service"
	holdingrepo "github.com/unipe/invest-graph/backend/server/internal/holding/repository"
	holdingsvc "github.com/unipe/invest-graph/backend/server/internal/holding/service"
	graphsvc "github.com/unipe/invest-graph/backend/server/internal/graph/service"
	"github.com/unipe/invest-graph/backend/server/internal/queue"
	pathsvc "github.com/unipe/invest-graph/backend/server/internal/path/service"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	seedsvc "github.com/unipe/invest-graph/backend/server/internal/seed/service"
	simsvc "github.com/unipe/invest-graph/backend/server/internal/similarity/service"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
	usersvc "github.com/unipe/invest-graph/backend/server/internal/user/service"
	"github.com/unipe/invest-graph/backend/server/internal/httpserver"
	"github.com/unipe/invest-graph/backend/server/internal/middleware"
	"github.com/unipe/invest-graph/backend/server/internal/migrate"
	"github.com/unipe/invest-graph/backend/server/internal/platform/postgres"
	redisplatform "github.com/unipe/invest-graph/backend/server/internal/platform/redis"
	redisc "github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := postgres.Open(dsn)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if skip := strings.TrimSpace(os.Getenv("SKIP_SQL_MIGRATIONS")); skip != "1" && !strings.EqualFold(skip, "true") {
		dir := strings.TrimSpace(os.Getenv("MIGRATIONS_DIR"))
		if dir == "" {
			dir = migrate.ResolveDir()
		}
		if dir != "" {
			sqlDB, err := db.DB()
			if err != nil {
				log.Fatalf("sql db: %v", err)
			}
			mctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			err = migrate.Up(mctx, sqlDB, dir)
			cancel()
			if err != nil {
				log.Fatalf("sql migrate: %v", err)
			}
			log.Printf("sql migrations applied from %s", dir)
		} else {
			log.Print("warning: SQL migrations skipped (set MIGRATIONS_DIR)")
		}
	}

	// Schema is owned by SQL migrations (migrations/*.sql). AutoMigrate conflicts with
	// hand-written UNIQUE constraints (e.g. assets.ticker) on Postgres.

	var rdb *redisc.Client
	if redisURL := strings.TrimSpace(os.Getenv("REDIS_URL")); redisURL != "" {
		rdb, err = redisplatform.Open(redisURL)
		if err != nil {
			log.Fatalf("redis: %v", err)
		}
		defer func() { _ = rdb.Close() }()
	}

	assetRepository := assetrepo.New(db)
	userRepository := userrepo.New(db)
	holdingRepository := holdingrepo.New(db)

	assetService := assetsvc.New(assetRepository)
	holdingService := holdingsvc.New(holdingRepository, userRepository, assetRepository)
	userService := usersvc.New(userRepository, holdingRepository)
	recommendationService := recsvc.New(userRepository, holdingRepository, assetRepository)
	similarityService := simsvc.New(userRepository, holdingRepository)
	graphService := graphsvc.New(userRepository, holdingRepository, assetRepository, recommendationService)
	clusterService := clustersvc.New(userRepository, holdingRepository)
	pathService := pathsvc.New(userRepository, holdingRepository, assetRepository)
	explanationRepository := explrepo.New(db)
	var queueClient *queue.Client
	if rdb != nil {
		queueClient = queue.New(rdb, os.Getenv("REDIS_QUEUE_KEY"))
	}
	explanationService := explsvc.New(explanationRepository, userRepository, recommendationService, queueClient)
	seedService := seedsvc.New(db)

	app := &httpserver.App{
		DB:                db,
		Redis:             rdb,
		InternalJobSecret: os.Getenv("INTERNAL_JOB_TOKEN"),
		Assets:            assetService,
		Users:             userService,
		Holdings:          holdingService,
		Recommendations:   recommendationService,
		Similarity:      similarityService,
		Graph:           graphService,
		Clusters:        clusterService,
		Paths:           pathService,
		Explanations:    explanationService,
		Seed:            seedService,
	}

	mwCfg := middleware.LoadConfigFromEnv(rdb)
	handler := httpserver.NewHandler(app, mwCfg)

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
