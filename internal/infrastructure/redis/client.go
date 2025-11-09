package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewClient(addr, password string, db int, ttl time.Duration) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return &Client{
		rdb: rdb,
		ttl: ttl,
	}, nil
}

func (c *Client) CheckAndSet(ctx context.Context, key string) (bool, error) {
	result := c.rdb.SetNX(ctx, key, time.Now().Unix(), c.ttl)
	if result.Err() != nil {
		return false, fmt.Errorf("redis setnx failed: %w", result.Err())
	}
	return result.Val(), nil
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

