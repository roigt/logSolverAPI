package repository

import (
	"LogSolver/internal/config"
	"LogSolver/internal/models"
	"context"
	"crypto/sha1"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	Ctx = context.Background()
	ttl = 5 * time.Minute
)

const (
	duplicateKeyPrefix = "logsolver:error:"
	solutionKeyPrefix  = "logsolver:fix:"
)

func NewRedis() *redis.Client {
	cfg := config.Redis()

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		Protocol: cfg.Protocol,
	})
	return rdb
}

func duplicateKey(msg string) string {
	return duplicateKeyPrefix + hashError(msg)
}

func solutionKey(msg string) string {
	return solutionKeyPrefix + hashError(msg)
}

func hashError(msg string) string {
	h := sha1.New()
	h.Write([]byte(msg))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func IsDuplicate(rdb *redis.Client, msg string) bool {
	key := duplicateKey(msg)

	exists, err := rdb.Exists(Ctx, key).Result()
	if err != nil {
		return false
	}

	if exists == 1 {
		return true
	}

	// expire après 5 minutes
	rdb.Set(Ctx, key, "1", ttl)
	return false
}

func GetCachedSolution(rdb *redis.Client, msg string) (models.Fix, bool) {
	key := solutionKey(msg)

	values, err := rdb.HGetAll(Ctx, key).Result()
	if err != nil || len(values) == 0 {
		return models.Fix{}, false
	}

	fix := models.Fix{
		Cause:    values["cause"],
		Solution: values["solution"],
	}

	return fix, true
}

func CacheSolution(rdb *redis.Client, msg string, cause string, solution string) error {
	key := solutionKey(msg)

	fix := map[string]interface{}{
		"cause":    cause,
		"solution": solution,
	}

	if _, err := rdb.HSet(Ctx, key, fix).Result(); err != nil {
		return err
	}
	return rdb.Expire(Ctx, key, ttl).Err()
}

func ClearAllCache(rdb *redis.Client) error {
	patterns := []string{
		duplicateKeyPrefix + "*",
		solutionKeyPrefix + "*",
	}

	for _, pattern := range patterns {
		var cursor uint64

		for {
			keys, nextCursor, err := rdb.Scan(Ctx, cursor, pattern, 100).Result()
			if err != nil {
				return err
			}

			if len(keys) > 0 {
				if err = rdb.Del(Ctx, keys...).Err(); err != nil {
					return err
				}
			}

			cursor = nextCursor
			if cursor == 0 {
				break
			}
		}
	}

	return nil
}
