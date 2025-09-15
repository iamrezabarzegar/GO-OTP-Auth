package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-otp-auth/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib" // Postgres driver
	"github.com/redis/go-redis/v9"
)

// Store holds the database and cache connections.
type Store struct {
	DB    *sql.DB
	Redis *redis.Client
}

// New creates a new Store with connections to the database and Redis.
func New(cfg *config.Config) (*Store, error) {
	db, err := newPostgres(cfg.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("could not connect to postgres: %w", err)
	}

	redisClient, err := newRedis(cfg.RedisAddr)
	if err != nil {
		return nil, fmt.Errorf("could not connect to redis: %w", err)
	}

	return &Store{
		DB:    db,
		Redis: redisClient,
	}, nil
}

func newPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func newRedis(addr string) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}

	return rdb, nil
}
