// Package redistest gives integration tests the Compose Redis.
package redistest

import (
	"testing"

<<<<<<< HEAD
	goredis "github.com/redis/go-redis/v9"

	"github.com/dev-marker/pulse/internal/platform/config"
	"github.com/dev-marker/pulse/internal/platform/redis"
=======
	"github.com/hoanganh0705/go-microservice/internal/platform/config"
	"github.com/hoanganh0705/go-microservice/internal/platform/redis"
	goredis "github.com/redis/go-redis/v9"
>>>>>>> origin/main
)

// Open returns a client for the Redis that Compose runs. Without Redis it skips
// the test, and says why.
func Open(t *testing.T) *goredis.Client {
	t.Helper()
	cfg, err := config.Load("test", "", func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	client, err := redis.Open(t.Context(), cfg.RedisURL)
	if err != nil {
		t.Skip("no Redis on localhost:6379, make up starts one")
	}
	t.Cleanup(func() { client.Close() })
	return client
<<<<<<< HEAD
}
=======
}
>>>>>>> origin/main
