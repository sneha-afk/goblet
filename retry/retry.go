// Package retry wraps around execution with retryable options.
package retry

import "time"

const zeroDuration = time.Duration(0)

func DefaultConfig() Config {
	return Config{
		Attempts:                     5,
		Delay:                        zeroDuration,
		currentDelay:                 zeroDuration,
		ExponentialBackoffMultiplier: 1,
	}
}

func Do(fn func() error, opts ...Option) error {
	// each option will mutate cfg
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	if err := cfg.Validate(); err != nil {
		return err
	}

	var lastError error
	for attempt := range cfg.Attempts {
		err := fn()
		if err == nil {
			return nil
		}
		lastError = err

		// don't sleep on the last iteration before the err
		if attempt == cfg.Attempts-1 {
			break
		}

		if cfg.currentDelay > zeroDuration {
			// TODO: take in a logger?
			time.Sleep(cfg.currentDelay)
			cfg.currentDelay *= time.Duration(cfg.ExponentialBackoffMultiplier)
		}
	}

	return lastError
}
