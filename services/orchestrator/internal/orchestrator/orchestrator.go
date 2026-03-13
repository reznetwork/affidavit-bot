package orchestrator

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Orchestrator struct {
	redis *redis.Client
	api   string
	mu    sync.Mutex
}

func New(redisAddr, apiURL string) (*Orchestrator, error) {
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Orchestrator{redis: rdb, api: apiURL}, nil
}

func (o *Orchestrator) Run() error {
	ctx := context.Background()

	// Health ticker
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			o.reportHealth(ctx)
		}
	}
}

func (o *Orchestrator) reportHealth(ctx context.Context) {
	key := "orchestrator:health"
	ts := time.Now().Unix()
	if err := o.redis.Set(ctx, key, ts, 60*time.Second).Err(); err != nil {
		log.Printf("health report: %v", err)
	}
}
