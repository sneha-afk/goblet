package retry

import (
	"fmt"
	"time"
)

type Config struct {
	Attempts int
	Delay    time.Duration
	// Not user-set, can be affected by other options (e.g. exp backoff)
	currentDelay                 time.Duration
	ExponentialBackoffMultiplier int
}

// Option is defined as such to mutate an running config struct
type Option func(*Config)

// Validate a Config struct, that may or may not be complete.
func (cfg Config) Validate() error {
	if cfg.Attempts < 0 {
		return fmt.Errorf("precondition: Attempts should be non-negative")
	}

	if cfg.Delay < zeroDuration {
		return fmt.Errorf("precondition: Delay between attempts should be non-negative")
	}

	if cfg.ExponentialBackoffMultiplier <= 0 {
		return fmt.Errorf("precondition: Multiplier should be positive")
	}

	return nil
}

// Attempts defines a simple constant number of retries.
// Must be a non-negative integer. Default: 5 attempts.
func Attempts(n int) Option {
	return func(c *Config) {
		c.Attempts = n
	}
}

// Delay defines a static time.Duration between attempts.
// Must be a non-negative time.Duration. Default: 0 (instantly retry)
func Delay(d time.Duration) Option {
	return func(c *Config) {
		c.Delay = d
		c.currentDelay = d
	}
}

// ExponentialBackoffMultiplier defines the multiplier to increase
// Config.Delay by in between attempts.
//
// e.g. if Delay = 1s and the multiplier is 2, the sequence of delays
// taken between attempts will be 1s, 2s, 4s, 8s, ...
// Must be a positive integer. Default: 1.
func ExponentialBackoffMultiplier(m int) Option {
	return func(c *Config) {
		c.ExponentialBackoffMultiplier = m
	}
}
