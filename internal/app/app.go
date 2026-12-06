package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
	movieadapter "github.com/unfadingdawn/go-course/internal/adapter/movie"
	"github.com/unfadingdawn/go-course/internal/adapter/postgres"
	redisadapter "github.com/unfadingdawn/go-course/internal/adapter/redis"
	"github.com/unfadingdawn/go-course/internal/config"
	"github.com/unfadingdawn/go-course/internal/database"
	"github.com/unfadingdawn/go-course/internal/usecase"
)

type App struct {
	Movies *usecase.MovieService
	Search *usecase.SearchService
	db     *sql.DB
	redis  *redis.Client
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	dbCtx, cancel := context.WithTimeout(ctx, cfg.OperationTimeout)
	db, err := database.Open(dbCtx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return nil, err
	}
	repository := postgres.NewMovieRepository(db)
	client := movieadapter.NewMovieClient(cfg.MovieBaseURL, cfg.UpstreamTimeout)
	redisClient := redis.NewClient(&redis.Options{
		Addr:                  cfg.RedisAddr,
		ContextTimeoutEnabled: true,
	})
	redisCtx, cancel := context.WithTimeout(ctx, cfg.OperationTimeout)
	err = redisClient.Ping(redisCtx).Err()
	cancel()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("connect to Redis: %w", err), redisClient.Close(), db.Close())
	}
	index := redisadapter.NewMovieIndex(redisClient)
	log.Print("Waiting for catalog initialization lock")
	err = database.WithCatalogLock(ctx, db, func(ctx context.Context) error {
		log.Print("Synchronizing movies with upstream")
		if err := usecase.NewMovieSynchronizer(client, repository).Sync(ctx); err != nil {
			return fmt.Errorf("synchronize movies: %w", err)
		}
		log.Print("Movie synchronization complete")
		log.Print("Building movie index")
		if err := usecase.NewMovieIndexBuilder(repository, index).Build(ctx); err != nil {
			return fmt.Errorf("build movie index: %w", err)
		}
		log.Print("Movie index complete")
		return nil
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("initialize catalog: %w", err), redisClient.Close(), db.Close())
	}
	cache := redisadapter.NewSearchCache(redisClient)
	return &App{
		Movies: usecase.NewMovieService(repository),
		Search: usecase.NewSearchService(repository, index, cache),
		db:     db,
		redis:  redisClient,
	}, nil
}

func (a *App) Ready(ctx context.Context) error {
	if err := a.db.PingContext(ctx); err != nil {
		return fmt.Errorf("check PostgreSQL readiness: %w", err)
	}
	if err := a.redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("check Redis readiness: %w", err)
	}
	return nil
}

func (a *App) Close() error {
	return errors.Join(a.db.Close(), a.redis.Close())
}
