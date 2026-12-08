package mysql

import (
	"context"
	"testing"
)

func TestUninitializedSafeAccess(t *testing.T) {
	reloadMutex.Lock()
	DB = nil
	reloadMutex.Unlock()

	if db := GetDB(); db != nil {
		t.Fatalf("expected nil GetDB when uninitialized, got %v", db)
	}
	if db := FromContext(context.Background()); db != nil {
		t.Fatalf("expected nil FromContext when uninitialized, got %v", db)
	}
}

func TestFormatParamDSN(t *testing.T) {
	plain := "root:pass@tcp(127.0.0.1:3306)/db"
	if got := formatParamDSN(plain); got != plain+"?charset=utf8mb4&parseTime=True&loc=Local" {
		t.Fatalf("unexpected formatted DSN: %q", got)
	}
	withQuery := "root:pass@tcp(127.0.0.1:3306)/db?timeout=3s"
	if got := formatParamDSN(withQuery); got != withQuery {
		t.Fatalf("should preserve existing query string: %q", got)
	}
}

func TestResolvePoolSettings(t *testing.T) {
	idle, open, idleTime, lifeTime := resolvePoolSettings(&DatabaseSetting{})
	if idle != 10 || open != 32 || idleTime.Minutes() != 5 || lifeTime.Minutes() != 30 {
		t.Fatalf("unexpected default pool settings: idle=%d open=%d idleTime=%v lifeTime=%v", idle, open, idleTime, lifeTime)
	}

	idle, open, idleTime, lifeTime = resolvePoolSettings(&DatabaseSetting{
		MaxIdleConns:   100,
		MaxOpenConns:   20,
		ConnMaxIdleSec: 60,
		ConnMaxLifeSec: 600,
	})
	if idle != 20 || open != 20 || idleTime.Seconds() != 60 || lifeTime.Seconds() != 600 {
		t.Fatalf("unexpected custom pool settings: idle=%d open=%d idleTime=%v lifeTime=%v", idle, open, idleTime, lifeTime)
	}
}

func TestInitializeWithErrorAndCloseSafe(t *testing.T) {
	if err := initializeWithError(nil); err == nil {
		t.Fatal("expected error for empty dbSettings")
	}
	if err := Close(); err != nil {
		t.Fatalf("Close when uninitialized should return nil, got %v", err)
	}
}
