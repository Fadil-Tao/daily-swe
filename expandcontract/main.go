package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/Fadil-Tao/daily-swe/expandcontract/internal/model"
	"github.com/Fadil-Tao/daily-swe/expandcontract/internal/query"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Ctrl-C stops the loop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://tano:tano@localhost:5440/tano"
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 2
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("create pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database can't connect: %v", err)
	}

	q := query.NewQuery(pool)
	for ctx.Err() == nil {
		order := model.Order{UserID: 1, MerchantID: 1, TotalCost: 25000, Status: "pending", Address: "test"}

		start := time.Now()

		err := q.InsertOrder(context.Background(), &order)

		if err != nil {
			log.Printf("insert failed: %v", err)
		} else {
			log.Printf("order %d inserted in %v", order.ID, time.Since(start))
		}
		time.Sleep(100 * time.Millisecond)
	}
}
