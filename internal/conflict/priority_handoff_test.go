package conflict

import (
	"context"
	"testing"
	"time"

	"hualong-patrol/internal/domain"
)

func waitForWaitlist(t *testing.T, lm *LockManager, key string, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if lm.WaitlistLen(key) == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("waitlist for %q did not reach %d (currently %d)", key, want, lm.WaitlistLen(key))
}

// TestReleasedVehicleGoesToMostUrgentWaiter checks that a contended vehicle is
// handed to the waiting task with the highest emergency level, and that the
// remaining waiters are then served in submission order.
func TestReleasedVehicleGoesToMostUrgentWaiter(t *testing.T) {
	const key = "vehicle:veh-a"
	lm := NewLockManager(nil)
	ctx := context.Background()

	if err := lm.Acquire(ctx, key, "task-holder", domain.UrgencyRoutine); err != nil {
		t.Fatalf("holder acquire: %v", err)
	}

	routineGot := make(chan error, 1)
	go func() { routineGot <- lm.Acquire(ctx, key, "task-routine", domain.UrgencyRoutine) }()
	waitForWaitlist(t, lm, key, 1)

	criticalGot := make(chan error, 1)
	go func() { criticalGot <- lm.Acquire(ctx, key, "task-critical", domain.UrgencyCritical) }()
	waitForWaitlist(t, lm, key, 2)

	lm.Release(key, "task-holder")

	select {
	case err := <-criticalGot:
		if err != nil {
			t.Fatalf("critical acquire: %v", err)
		}
	case err := <-routineGot:
		if err != nil {
			t.Fatalf("routine acquire: %v", err)
		}
		t.Fatalf("routine task got %q while a critical task was waiting", key)
	case <-time.After(2 * time.Second):
		t.Fatalf("no waiter was granted %q after the holder released it", key)
	}

	if got, ok := lm.Holder(key); !ok || got != "task-critical" {
		t.Fatalf("holder of %q = %q (ok=%v), want task-critical", key, got, ok)
	}
	if n := lm.WaitlistLen(key); n != 1 {
		t.Fatalf("waitlist len = %d, want 1 (the routine task still waiting)", n)
	}

	lm.Release(key, "task-critical")

	select {
	case err := <-routineGot:
		if err != nil {
			t.Fatalf("routine acquire: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("routine task never got %q after the critical task released it", key)
	}

	if got, ok := lm.Holder(key); !ok || got != "task-routine" {
		t.Fatalf("holder of %q = %q (ok=%v), want task-routine", key, got, ok)
	}
	if n := lm.WaitlistLen(key); n != 0 {
		t.Fatalf("waitlist len = %d, want 0", n)
	}

	lm.Release(key, "task-routine")
	if _, ok := lm.Holder(key); ok {
		t.Fatalf("%q still has a holder after the last release", key)
	}
}
