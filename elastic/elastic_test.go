package elastic

import (
	"strings"
	"testing"
)

func TestNewClientNoArgsErrorNoPanic(t *testing.T) {
	dbMutex.Lock()
	ElasticMap = make(map[string]*Elastic)
	dbMutex.Unlock()

	if _, err := NewClient(); err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected error mentioning default, got: %v", err)
	}
}
