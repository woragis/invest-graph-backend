package queue

import (
	"context"
	"encoding/json"
	"fmt"

	redisc "github.com/redis/go-redis/v9"
)

const (
	defaultListKey       = "investgraph:jobs"
	schemaVersion        = 1
	jobTypeExplain       = "recommendation.explain"
)

type Client struct {
	rdb *redisc.Client
	key string
}

func New(rdb *redisc.Client, listKey string) *Client {
	if listKey == "" {
		listKey = defaultListKey
	}
	return &Client{rdb: rdb, key: listKey}
}

type jobEnvelope struct {
	SchemaVersion int            `json:"schema_version"`
	Type          string         `json:"type"`
	Payload       map[string]any `json:"payload"`
}

func (c *Client) EnqueueRecommendationExplain(ctx context.Context, jobID string) error {
	env := jobEnvelope{
		SchemaVersion: schemaVersion,
		Type:          jobTypeExplain,
		Payload: map[string]any{
			"job_id": jobID,
		},
	}
	raw, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("job marshal: %w", err)
	}
	return c.rdb.LPush(ctx, c.key, raw).Err()
}
