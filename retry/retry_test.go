package retry_test

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/sneha-afk/goblet/retry"
)

func TestIntAttempts(t *testing.T) {
	tests := []struct {
		name        string
		numAttempts int
		expectErr   bool
	}{
		{
			name:        "retries a non-zero attempt of times",
			numAttempts: 3,
			expectErr:   false,
		},
		{
			name:        "zero attempts is okay",
			numAttempts: 0,
			expectErr:   false,
		},
		{
			name:        "negative attempts doesn't make sense",
			numAttempts: -1,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0

			err := retry.Do(func() error {
				// this func will succeed on the last attempt
				if attempts+1 >= tt.numAttempts {
					return nil
				}

				attempts++
				return fmt.Errorf(":(")
			}, retry.Attempts(tt.numAttempts))

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, but got none: test '%v'", tt.name)
				}
			} else {
				if err != nil {
					t.Fatalf("did not expect error, but got one: %v", err)
				}

				if attempts > tt.numAttempts {
					t.Fatalf("took too many attempts: %v", attempts)
				}
			}
		})
	}
}

func TestDelaysBetweenAttempts(t *testing.T) {
	tests := []struct {
		name      string
		delay     time.Duration
		expectErr bool
	}{
		{
			name:      "second beteween two attempts",
			delay:     time.Second,
			expectErr: false,
		},
		{
			name:      "zero duration means retrying immediately",
			delay:     time.Duration(0),
			expectErr: false,
		},
		{
			name:  "negative duration should be ignored as immediate",
			delay: time.Duration(-1),
			// Should not pass validation
			expectErr: true,
		},
	}

	for _, tt := range tests {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()

			attempts := 0
			lastCallTime := start
			var sinceLastCall time.Duration
			err := retry.Do(func() error {
				sinceLastCall = time.Since(lastCallTime)
				lastCallTime = time.Now()

				if attempts > 0 {
					return nil
				}
				attempts++

				return fmt.Errorf(":(")
			}, retry.Attempts(5), retry.Delay(tt.delay))

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, but got none: test '%v'", tt.name)
				}
			} else {
				if err != nil {
					t.Fatalf("did not expect error, but got one: %v", err)
				}

				if sinceLastCall != tt.delay {
					t.Fatalf("did not wait the correct amount between delays, expected %v, saw %v", tt.delay, sinceLastCall)
				}
			}
		})
	}
}
