package middleware

import (
	"os"
	"strconv"
	"strings"

	redisc "github.com/redis/go-redis/v9"
)

type Config struct {
	CORSOrigins          []string
	CORSAllowCredentials bool
	RateLimitEnabled     bool
	RateLimitRPM         int
	MetricsEnabled       bool
	Redis                *redisc.Client
}

func LoadConfigFromEnv(redis *redisc.Client) Config {
	origins := []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	if v := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); v != "" {
		origins = nil
		for _, part := range strings.Split(v, ",") {
			if o := strings.TrimSpace(part); o != "" {
				origins = append(origins, o)
			}
		}
	}
	allowCreds := true
	if v := strings.TrimSpace(os.Getenv("CORS_ALLOW_CREDENTIALS")); v == "0" || strings.EqualFold(v, "false") {
		allowCreds = false
	}
	rateEnabled := false
	if v := strings.TrimSpace(os.Getenv("RATE_LIMIT_ENABLED")); v == "1" || strings.EqualFold(v, "true") {
		rateEnabled = true
	}
	metricsOn := false
	if v := strings.TrimSpace(os.Getenv("METRICS_ENABLED")); v == "1" || strings.EqualFold(v, "true") {
		metricsOn = true
	}
	return Config{
		CORSOrigins:          origins,
		CORSAllowCredentials: allowCreds,
		RateLimitEnabled:     rateEnabled && redis != nil,
		RateLimitRPM:         envInt("RATE_LIMIT_RPM", 120),
		MetricsEnabled:       metricsOn,
		Redis:                redis,
	}
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
