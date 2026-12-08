package clickhouse

import (
	"testing"
	"time"
)

func TestNormalizeDSN(t *testing.T) {
	if got := normalizeDSN("default:@127.0.0.1:9000/default"); got != "clickhouse://default:@127.0.0.1:9000/default" {
		t.Fatalf("unexpected normalized DSN: %q", got)
	}
	if got := normalizeDSN("clickhouse://default:@127.0.0.1:9000/default"); got != "clickhouse://default:@127.0.0.1:9000/default" {
		t.Fatalf("should not double-prefix DSN: %q", got)
	}
	if got := normalizeDSN("   "); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestResolvePoolConfig(t *testing.T) {
	idle, open, idleTime, lifeTime := resolvePoolConfig(PoolConfig{})
	if idle != 5 || open != 20 || idleTime != 2*time.Minute || lifeTime != 10*time.Minute {
		t.Fatalf("unexpected default pool config: idle=%d open=%d idleTime=%v lifeTime=%v", idle, open, idleTime, lifeTime)
	}

	idle, open, idleTime, lifeTime = resolvePoolConfig(PoolConfig{
		MaxIdleConns:   50,
		MaxOpenConns:   15,
		ConnMaxIdleSec: 90,
		ConnMaxLifeSec: 300,
	})
	if idle != 15 || open != 15 || idleTime != 90*time.Second || lifeTime != 300*time.Second {
		t.Fatalf("unexpected clamped custom pool config: idle=%d open=%d idleTime=%v lifeTime=%v", idle, open, idleTime, lifeTime)
	}
}

func TestCloseUninitializedSafe(t *testing.T) {
	if err := Close(); err != nil {
		t.Fatalf("Close when uninitialized should return nil, got %v", err)
	}
}
