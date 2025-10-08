package cache

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	redisClient *redis.Client
}

func NewCache(addr, password string, db int) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Test connection
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("unable to connect to Redis: %w", err)
	}

	return &Cache{redisClient: client}, nil
}

func NewCacheWithClient(redisClient *redis.Client) *Cache {
	return &Cache{redisClient: redisClient}
}

func GenerateKey(prefix string, data map[string]interface{}) string {
	// Extract keys and sort them
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys) // Sort keys alphabetically

	// Build the key
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%v", k, data[k]))
	}

	// Return formatted key
	return fmt.Sprintf("%s%s", prefix, strings.Join(parts, "@"))
}

func (c *Cache) GetOrSet(
	ctx context.Context,
	key string,
	ttl time.Duration,
	fetchFunc func() (string, error),
) (string, error) {
	// Ensure redisClient was initialized
	if c.redisClient == nil {
		return "", fmt.Errorf("redis client not initialized")
	}

	// Try to get the value from Redis
	val, err := c.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		// Key not found → call fetchFunc to get data
		freshData, fetchErr := fetchFunc()
		if fetchErr != nil {
			return "", fetchErr
		}

		// Store the fresh data with the provided TTL
		if setErr := c.redisClient.Set(ctx, key, freshData, ttl).Err(); setErr != nil {
			return "", setErr
		}
		return freshData, nil

	} else if err != nil {
		// Some other Redis error
		return "", err
	}

	// If we got a value from Redis, return it
	return val, nil
}

// Placeholder, should be function using generics and structs
func (c *Cache) GetOrSet2(
	ctx context.Context,
	delimiter string,
	key string,
	ttl time.Duration,
	fetchFunc func() (string, string, error),
) (string, string, error) {

	// Ensure redisClient was initialized
	if c.redisClient == nil {
		return "", "", fmt.Errorf("redis client not initialized; call cache.InitRedis() first")
	}

	// Try to get the value from Redis
	val, err := c.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		// Key not found → call fetchFunc to get data
		result1, result2, fetchErr := fetchFunc()
		if fetchErr != nil {
			return "", "", fetchErr
		}
		value := strings.Join([]string{result1, result2}, delimiter)

		// Store the fresh data with the provided TTL
		if setErr := c.redisClient.Set(ctx, key, value, ttl).Err(); setErr != nil {
			return "", "", setErr
		}
		return result1, result2, nil

	} else if err != nil {
		// Some other Redis error
		return "", "", err
	}
	res := strings.Split(val, delimiter)
	if len(res) != 2 {
		return "", "", fmt.Errorf("cached data %q is invalid, expected 2 parts", val)
	}
	// If we got a value from Redis, return it
	return res[0], res[1], nil
}

var luaScript = `
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return 0 -- Message is the same, do NOT send
	else
		redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[2])
		return 1 -- Message is different or key does not exist, allow sending
	end
`

func (c *Cache) IsEqualKeyValue(ctx context.Context, key string, message string, ttl time.Duration) (bool, error) {
	result, err := c.redisClient.Eval(
		ctx,
		luaScript,
		[]string{key},
		message,
		int(ttl.Seconds()),
	).Result()
	if err != nil {
		return false, err
	}

	return result.(int64) == 1, nil
}

func (c *Cache) Close() error {
	if c.redisClient == nil {
		return nil
	}
	return c.redisClient.Close()
}
