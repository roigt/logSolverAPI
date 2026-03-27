package repository

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestNewRedisUsesDefaultConnectionOptions(t *testing.T) {
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("REDIS_PROTOCOL", "")

	rdb := NewRedis()
	t.Cleanup(func() {
		_ = rdb.Close()
	})

	opts := rdb.Options()
	if opts.Addr != "localhost:6379" {
		t.Fatalf("Addr = %q, want %q", opts.Addr, "localhost:6379")
	}
	if opts.DB != 0 {
		t.Fatalf("DB = %d, want %d", opts.DB, 0)
	}
	if opts.Password != "" {
		t.Fatalf("Password = %q, want empty password", opts.Password)
	}
	if opts.Protocol != 2 {
		t.Fatalf("Protocol = %d, want %d", opts.Protocol, 2)
	}
}

func TestNewRedisUsesEnvConfiguration(t *testing.T) {
	t.Setenv("REDIS_ADDR", "redis.internal:6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "4")
	t.Setenv("REDIS_PROTOCOL", "3")

	rdb := NewRedis()
	t.Cleanup(func() {
		_ = rdb.Close()
	})

	opts := rdb.Options()
	if opts.Addr != "redis.internal:6380" {
		t.Fatalf("Addr = %q, want %q", opts.Addr, "redis.internal:6380")
	}
	if opts.DB != 4 {
		t.Fatalf("DB = %d, want %d", opts.DB, 4)
	}
	if opts.Password != "secret" {
		t.Fatalf("Password = %q, want %q", opts.Password, "secret")
	}
	if opts.Protocol != 3 {
		t.Fatalf("Protocol = %d, want %d", opts.Protocol, 3)
	}
}

func TestCacheSolutionAndGetCachedSolution(t *testing.T) {
	redisServer := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
		redisServer.Close()
	})

	logLine := "ERROR database unavailable"
	if err := CacheSolution(rdb, logLine, "Database down", "Restart the database"); err != nil {
		t.Fatalf("CacheSolution() error = %v", err)
	}

	fix, found := GetCachedSolution(rdb, logLine)
	if !found {
		t.Fatal("GetCachedSolution() found = false, want true")
	}
	if fix.Cause != "Database down" {
		t.Fatalf("cause = %q, want %q", fix.Cause, "Database down")
	}
	if fix.Solution != "Restart the database" {
		t.Fatalf("solution = %q, want %q", fix.Solution, "Restart the database")
	}
}

func TestIsDuplicateTracksMessages(t *testing.T) {
	redisServer := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
		redisServer.Close()
	})

	logLine := "ERROR duplicate check"
	if duplicate := IsDuplicate(rdb, logLine); duplicate {
		t.Fatal("first IsDuplicate() = true, want false")
	}
	if duplicate := IsDuplicate(rdb, logLine); !duplicate {
		t.Fatal("second IsDuplicate() = false, want true")
	}
}

func TestClearAllCacheRemovesTrackedKeys(t *testing.T) {
	redisServer := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
		redisServer.Close()
	})

	logLine := "ERROR clear cache"
	if err := CacheSolution(rdb, logLine, "cause", "solution"); err != nil {
		t.Fatalf("CacheSolution() error = %v", err)
	}
	if duplicate := IsDuplicate(rdb, logLine); duplicate {
		t.Fatal("seed duplicate marker = true, want false")
	}

	if err := ClearAllCache(rdb); err != nil {
		t.Fatalf("ClearAllCache() error = %v", err)
	}

	if duplicate := IsDuplicate(rdb, logLine); duplicate {
		t.Fatal("IsDuplicate() after ClearAllCache = true, want false")
	}

	if _, found := GetCachedSolution(rdb, logLine); found {
		t.Fatal("GetCachedSolution() after ClearAllCache = true, want false")
	}
}
