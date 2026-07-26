package retry

import (
	"fmt"
	"time"
)

type Config struct {
	Attempts int
	Delay    time.Duration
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

	return nil
}

// Attempts defines a simple constant number of retries.
func Attempts(n int) Option {
	return func(c *Config) {
		c.Attempts = n
	}
}

// Delay defines a static time.Duration between attempts.
func Delay(d time.Duration) Option {
	return func(c *Config) {
		c.Delay = d
	}
}
