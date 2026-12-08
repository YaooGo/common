package redis

import (
	"strings"
	"testing"
	"time"
)

func TestNewClientAndClusterNoArgsErrorNoPanic(t *testing.T) {
	dbMutex.Lock()
	DB = make(map[string]*RdsClient)
	Cluster = make(map[string]*RdsCluster)
	dbMutex.Unlock()

	if _, err := NewClient(); err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected error mentioning default, got: %v", err)
	}
	if _, err := NewCluster(); err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected error mentioning default, got: %v", err)
	}
}

func TestInitializeClusterNoHardcodedPassword(t *testing.T) {
	c1 := initializeCluster([]string{"127.0.0.1:7000"}, "")
	defer c1.Close()
	if c1.Options().Password != "" {
		t.Fatalf("expected empty password when not configured, got %q", c1.Options().Password)
	}

	c2 := initializeCluster([]string{"redis://:mysecret@127.0.0.1:7000/0"}, "")
	defer c2.Close()
	if c2.Options().Password != "mysecret" || len(c2.Options().Addrs) != 1 || c2.Options().Addrs[0] != "127.0.0.1:7000" {
		t.Fatalf("unexpected cluster options: addrs=%v password=%q", c2.Options().Addrs, c2.Options().Password)
	}
}

func TestClientAndClusterTimeoutDefaults(t *testing.T) {
	cli, err := buildClient("redis://127.0.0.1:6379/0")
	if err != nil {
		t.Fatalf("buildClient failed: %v", err)
	}
	defer cli.Close()
	opt := cli.Options()
	if opt.DialTimeout != defaultDialTimeout || opt.ReadTimeout != defaultReadTimeout || opt.WriteTimeout != defaultWriteTimeout ||
		opt.PoolTimeout != defaultPoolTimeout || opt.IdleTimeout != defaultIdleTimeout || opt.MaxRetries != defaultMaxRetries ||
		opt.MinIdleConns != defaultMinIdleConns {
		t.Fatalf("unexpected client default options: %+v", opt)
	}

	customCli, err := buildClient("redis://127.0.0.1:6379/0?dial_timeout=5s&read_timeout=7s&max_retries=4")
	if err != nil {
		t.Fatalf("buildClient custom failed: %v", err)
	}
	defer customCli.Close()
	if customCli.Options().DialTimeout != 5*time.Second || customCli.Options().ReadTimeout != 7*time.Second || customCli.Options().MaxRetries != 4 {
		t.Fatalf("custom URL options should be preserved: %+v", customCli.Options())
	}

	if _, err := buildCluster(nil, ""); err == nil {
		t.Fatal("expected error for empty cluster addrs")
	}
	cls, err := buildCluster([]string{"127.0.0.1:7000"}, "pwd")
	if err != nil {
		t.Fatalf("buildCluster failed: %v", err)
	}
	defer cls.Close()
	cOpt := cls.Options()
	if cOpt.DialTimeout != defaultDialTimeout || cOpt.ReadTimeout != defaultReadTimeout || cOpt.WriteTimeout != defaultWriteTimeout ||
		cOpt.PoolTimeout != defaultPoolTimeout || cOpt.IdleTimeout != defaultIdleTimeout || cOpt.MaxRetries != defaultMaxRetries ||
		cOpt.MinIdleConns != defaultMinIdleConns {
		t.Fatalf("unexpected cluster default options: %+v", cOpt)
	}
}

func TestCloseClearsClients(t *testing.T) {
	cli, err := buildClient("redis://127.0.0.1:6379/0")
	if err != nil {
		t.Fatal(err)
	}
	dbMutex.Lock()
	DB["default"] = cli
	dbMutex.Unlock()

	if err := Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if _, err := NewClient(); err == nil {
		t.Fatal("expected error after Close")
	}
}
