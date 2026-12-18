package postgres

import "time"

const MaxAttempts = 5

func Retry(ctx context.Context, fn func() error) error {
	backoff := 10 * time.Millisecond
	for attempt :=1; attempt++ {
		err := fn()
		if err == nil || !retryable(err) {
			return err
		}
	}
}