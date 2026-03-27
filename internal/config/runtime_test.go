package config

import "testing"

func TestHTTPListenAddrDefaultsToPort8002(t *testing.T) {
	t.Setenv("APP_PORT", "")

	if got := HTTPListenAddr(); got != ":8002" {
		t.Fatalf("HTTPListenAddr() = %q, want %q", got, ":8002")
	}
}

func TestHTTPListenAddrAcceptsPortWithoutColon(t *testing.T) {
	t.Setenv("APP_PORT", "9000")

	if got := HTTPListenAddr(); got != ":9000" {
		t.Fatalf("HTTPListenAddr() = %q, want %q", got, ":9000")
	}
}

func TestHTTPListenAddrAcceptsPortWithColon(t *testing.T) {
	t.Setenv("APP_PORT", ":9100")

	if got := HTTPListenAddr(); got != ":9100" {
		t.Fatalf("HTTPListenAddr() = %q, want %q", got, ":9100")
	}
}

func TestSQLiteDSNUsesEnvOverride(t *testing.T) {
	t.Setenv("SQLITE_DSN", "custom.sqlite")

	if got := SQLiteDSN("logServer.db"); got != "custom.sqlite" {
		t.Fatalf("SQLiteDSN() = %q, want %q", got, "custom.sqlite")
	}
}

func TestSQLiteDSNFallsBackToDefault(t *testing.T) {
	t.Setenv("SQLITE_DSN", "")

	if got := SQLiteDSN("logServer.db"); got != "logServer.db" {
		t.Fatalf("SQLiteDSN() = %q, want %q", got, "logServer.db")
	}
}

func TestRedisUsesDefaults(t *testing.T) {
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("REDIS_PROTOCOL", "")

	got := Redis()

	if got.Addr != "localhost:6379" {
		t.Fatalf("Addr = %q, want %q", got.Addr, "localhost:6379")
	}
	if got.Password != "" {
		t.Fatalf("Password = %q, want empty password", got.Password)
	}
	if got.DB != 0 {
		t.Fatalf("DB = %d, want %d", got.DB, 0)
	}
	if got.Protocol != 2 {
		t.Fatalf("Protocol = %d, want %d", got.Protocol, 2)
	}
}

func TestRedisUsesEnvOverrides(t *testing.T) {
	t.Setenv("REDIS_ADDR", "redis.internal:6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "4")
	t.Setenv("REDIS_PROTOCOL", "3")

	got := Redis()

	if got.Addr != "redis.internal:6380" {
		t.Fatalf("Addr = %q, want %q", got.Addr, "redis.internal:6380")
	}
	if got.Password != "secret" {
		t.Fatalf("Password = %q, want %q", got.Password, "secret")
	}
	if got.DB != 4 {
		t.Fatalf("DB = %d, want %d", got.DB, 4)
	}
	if got.Protocol != 3 {
		t.Fatalf("Protocol = %d, want %d", got.Protocol, 3)
	}
}

func TestRedisUsesDefaultDBWhenEnvIsInvalid(t *testing.T) {
	t.Setenv("REDIS_DB", "invalid")

	got := Redis()

	if got.DB != 0 {
		t.Fatalf("DB = %d, want %d", got.DB, 0)
	}
}
