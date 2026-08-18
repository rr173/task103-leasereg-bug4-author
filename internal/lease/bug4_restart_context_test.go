package lease

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRestartRecoverHonorsCanceledContext(t *testing.T) {
	m, _, clock, _ := newManager(t, time.Unix(1000, 0))
	if _, _, err := m.Acquire(context.Background(), "R", "alice", 10); err != nil {
		t.Fatal(err)
	}
	clock.Advance(20 * time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.RestartRecover(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("RestartRecover err = %v, want context.Canceled", err)
	}
}
