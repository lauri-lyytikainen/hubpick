package github

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

var ErrUnauthorized = errors.New("github: token rejected (401)")

type RateLimitError struct {
	Reset time.Time
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("github: rate limit reached, resets at %s", e.Reset.Format("15:04"))
}

func parseReset(h string) time.Time {
	secs, err := strconv.ParseInt(h, 10, 64)
	if err != nil {
		return time.Now().Add(time.Minute)
	}
	return time.Unix(secs, 0)
}
