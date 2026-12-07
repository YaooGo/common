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
