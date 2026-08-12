package database

import (
	"context"
	"testing"
	"time"
)

// TestNewPool_InvalidDSN verifies that NewPool returns a wrapped error instead
// of panicking when given a malformed DSN (spec Block 1 — error handling).
func TestNewPool_InvalidDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, "not-a-valid-dsn")

	if err == nil {
		t.Fatal("expected NewPool to return an error for an invalid DSN, got nil")
	}
	if pool != nil {
		t.Fatal("expected NewPool to return a nil pool when it errors")
	}
}
