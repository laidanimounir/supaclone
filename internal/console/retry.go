package console

import (
	"fmt"
	"time"
)

type RetryConfig struct {
	MaxAttempts int
	Delay       time.Duration
	Backoff     float64
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 3,
		Delay:       2 * time.Second,
		Backoff:     2.0,
	}
}

func Retry(operation string, fn func() error) error {
	return RetryWithConfig(DefaultRetryConfig(), operation, fn)
}

func RetryWithConfig(cfg RetryConfig, operation string, fn func() error) error {
	var lastErr error
	delay := cfg.Delay

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		if attempt < cfg.MaxAttempts {
			fmt.Printf("  %s %s (attempt %d/%d failed, retrying in %s...)\n",
				WarnIcon, Dim.Render(operation), attempt, cfg.MaxAttempts, delay.Round(time.Second))
			time.Sleep(delay)
			delay = time.Duration(float64(delay) * cfg.Backoff)
		}
	}

	return fmt.Errorf("%s after %d attempts: %w", operation, cfg.MaxAttempts, lastErr)
}
