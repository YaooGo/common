package redis

import (
	"strings"
	"testing"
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
