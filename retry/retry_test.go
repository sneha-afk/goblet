package retry_test

import (
	"fmt"
	"math"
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

func TestDoesNotSleepOnLastAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		err := retry.Do(func() error {
			// will never succeed
			return fmt.Errorf(":(")
		}, retry.Attempts(5), retry.Delay(time.Second))
		totalTime := time.Since(start)

		if err == nil {
			t.Fatalf("should have failed but did not")
		}

		expectedTotalTime := time.Second * 5
		if expectedTotalTime < totalTime {
			t.Fatalf("spend too long, expected total time of %v, got %v", expectedTotalTime, totalTime)
		}
	})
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

				if attempts > 2 {
					return nil
				}
				attempts++

				return fmt.Errorf(":(")
			}, retry.Attempts(5), retry.Delay(tt.delay))

			totalTime := time.Since(start)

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

				// note that attempts is added to before the end of the func, so it is how many loops were done
				expectedTotalTime := tt.delay * time.Duration(attempts)
				if expectedTotalTime < totalTime {
					t.Fatalf("spend too long, expected total time of %v, got %v", expectedTotalTime, totalTime)
				}
			}
		})
	}
}

func TestExponentialBackoff(t *testing.T) {
	tests := []struct {
		name       string
		delay      time.Duration
		multiplier int
		expectErr  bool
	}{
		{
			name:       "handles positive mults",
			delay:      time.Second,
			multiplier: 2,
			expectErr:  false,
		},
		{
			name:       "raises on non-positive mults",
			delay:      time.Second,
			multiplier: 0,
			expectErr:  true,
		},
		{
			name:       "doesn't mind zero delay",
			delay:      time.Duration(0),
			multiplier: 2,
			expectErr:  false,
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

				if attempts > 3 {
					return nil
				}
				attempts++

				return fmt.Errorf(":(")
			}, retry.Attempts(5), retry.Delay(tt.delay), retry.ExponentialBackoffMultiplier(tt.multiplier))

			t.Log("last amount of time slept: ", sinceLastCall)

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, but got none: test '%v'", tt.name)
				}
			} else {
				if err != nil {
					t.Fatalf("did not expect error, but got one: %v", err)
				}

				// multiplies attempts - 1 times (first attempt was unaffected)
				expectedLastSleep := tt.delay * time.Duration(math.Pow(float64(tt.multiplier), float64(attempts-1)))
				if sinceLastCall != expectedLastSleep {
					t.Fatalf("did not wait the correct amount between delays, expected %v, saw %v", expectedLastSleep, sinceLastCall)
				}
			}
		})
	}
}
