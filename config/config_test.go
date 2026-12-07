package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestUninitializedSafeAccess(t *testing.T) {
	mu.Lock()
	config = nil
	mu.Unlock()

	if err := Load("any", &struct{}{}); err == nil {
		t.Fatal("expected error when config is not initialized")
	}
	if got := GetHost(); got != "127.0.0.1" {
		t.Fatalf("expected default host 127.0.0.1, got %q", got)
	}
	if got := GetPort(); got != "8080" {
		t.Fatalf("expected default port 8080, got %q", got)
	}
	if got := GetGrpcPort(); got != "9090" {
		t.Fatalf("expected default grpc port 9090, got %q", got)
	}
	if got := GetGinMode(); got != "debug" {
		t.Fatalf("expected default gin mode debug, got %q", got)
	}
	if _, err := GetClintConfig("svc"); err == nil {
		t.Fatal("expected error from GetClintConfig when uninitialized")
	}
	if got := GetALLConfig(); got != nil {
		t.Fatalf("expected nil from GetALLConfig when uninitialized, got %v", got)
	}
}

func TestNewConfigAndConcurrentLoad(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	content := `{
		"host": "10.0.0.1",
		"port": "9000",
		"debugMode": false,
		"client": {
			"svc": {"base_uri": "http://127.0.0.1:8081"}
		}
	}`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := NewConfig(cfgPath); err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	// Failed reload should not wipe existing config
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{invalid"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := NewConfig(badPath); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if got := GetHost(); got != "10.0.0.1" {
		t.Fatalf("expected existing config preserved, got host %q", got)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = GetHost()
			_ = GetGinMode()
			hc, err := GetClintConfig("svc")
			if err != nil || hc.Timeout != 20 {
				t.Errorf("unexpected client config: %v, %v", hc, err)
			}
		}()
	}
	wg.Wait()
}
