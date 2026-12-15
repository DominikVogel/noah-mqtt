package misc

import (
	"log/slog"
	"time"
)

// RetryPolicy describes how often and how long to wait between attempts.
type RetryPolicy struct {
	// Attempts is the total number of attempts (1 = no retry).
	Attempts int
	// Delay is the wait time before the first retry. It doubles on every further retry.
	Delay time.Duration
	// MaxDelay caps the wait time between two attempts.
	MaxDelay time.Duration
}

// Retry runs fn until it succeeds or the policy's attempts are exhausted.
// The error of the last attempt is returned.
func Retry(operation string, policy RetryPolicy, fn func() error) error {
	attempts := policy.Attempts
	if attempts < 1 {
		attempts = 1
	}

	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if attempt == attempts {
			break
		}

		wait := Backoff(policy.Delay, policy.MaxDelay, attempt)
		slog.Warn("attempt failed, retrying",
			slog.String("operation", operation),
			slog.Int("attempt", attempt),
			slog.Int("maxAttempts", attempts),
			slog.String("wait", wait.String()),
			slog.String("error", err.Error()))
		<-time.After(wait)
	}
	return err
}

// Backoff returns the exponential wait time for the given attempt (starting at 1).
func Backoff(delay time.Duration, maxDelay time.Duration, attempt int) time.Duration {
	wait := delay
	for i := 1; i < attempt; i++ {
		wait *= 2
		if maxDelay > 0 && wait >= maxDelay {
			return maxDelay
		}
	}
	if maxDelay > 0 && wait > maxDelay {
		return maxDelay
	}
	return wait
}
