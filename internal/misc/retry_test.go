package misc

import (
	"errors"
	"testing"
	"time"
)

func TestRetrySucceedsAfterFailures(t *testing.T) {
	calls := 0
	err := Retry("test", RetryPolicy{Attempts: 3, Delay: time.Millisecond}, func() error {
		calls++
		if calls < 3 {
			return errors.New("EOF")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestRetryReturnsLastError(t *testing.T) {
	calls := 0
	err := Retry("test", RetryPolicy{Attempts: 2, Delay: time.Millisecond}, func() error {
		calls++
		return errors.New("EOF")
	})
	if err == nil || calls != 2 {
		t.Fatalf("expected error after 2 calls, got err=%v calls=%d", err, calls)
	}
}

func TestRetryWithZeroAttemptsRunsOnce(t *testing.T) {
	calls := 0
	_ = Retry("test", RetryPolicy{}, func() error {
		calls++
		return errors.New("fail")
	})
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestBackoff(t *testing.T) {
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, 5 * time.Second},
		{2, 10 * time.Second},
		{3, 20 * time.Second},
		{10, time.Minute},
	}
	for _, c := range cases {
		if got := Backoff(5*time.Second, time.Minute, c.attempt); got != c.want {
			t.Errorf("attempt %d: want %s, got %s", c.attempt, c.want, got)
		}
	}
}
