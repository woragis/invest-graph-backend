package redis

import (
	"context"
	"fmt"

	redisc "github.com/redis/go-redis/v9"
)

// Open parses REDIS_URL and returns a client.
func Open(raw string) (*redisc.Client, error) {
	opts, err := redisc.ParseURL(raw)
	if err != nil {
		return nil, fmt.Errorf("redis parse url: %w", err)
	}
	return redisc.NewClient(opts), nil
}

// Ping checks connectivity.
func Ping(ctx context.Context, c *redisc.Client) error {
	if c == nil {
		return fmt.Errorf("redis client is nil")
	}
	return c.Ping(ctx).Err()
}
