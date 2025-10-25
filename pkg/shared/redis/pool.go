package redis

import (
    "context"
    "time"

    rds "github.com/redis/go-redis/v9"

    "livecaption/pkg/shared/config"
)

var client *rds.Client

// GetClient returns a lazily-initialized Redis client using values from shared config
func GetClient() *rds.Client {
    if client != nil {
        return client
    }
    // ensure config loaded
    if config.AppName == "" {
        config.Load()
    }

    client = rds.NewClient(&rds.Options{
        Addr:         config.RedisAddr,
        Password:     config.RedisPassword,
        DB:           config.RedisDB,
        PoolSize:     config.RedisPoolSize,
        MinIdleConns: config.RedisMinIdle,
        ReadTimeout:  2 * time.Second,
        WriteTimeout: 2 * time.Second,
    })
    return client
}

// Ping verifies connectivity to Redis with a short timeout
func Ping(ctx context.Context) error {
    c := GetClient()
    ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    return c.Ping(ctx).Err()
}

// Close closes the global client
func Close() error {
    if client == nil {
        return nil
    }
    return client.Close()
}
