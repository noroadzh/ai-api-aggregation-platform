package license

import (
	"fmt"
	"time"
)

// Info is private-deployment license metadata (F-05).
type Info struct {
	Mode            string // instance | node | volume
	InstanceID      string
	MaxNodes        int
	VolumeTokenYear int64
	ExpiresAt       time.Time
}

func (i Info) Valid(at time.Time) error {
	if i.ExpiresAt.IsZero() {
		return nil
	}
	if at.After(i.ExpiresAt) {
		return fmt.Errorf("license expired at %s", i.ExpiresAt.UTC().Format(time.RFC3339))
	}
	return nil
}

func (i Info) ExpiringSoon(at time.Time, within time.Duration) bool {
	if i.ExpiresAt.IsZero() {
		return false
	}
	return !at.After(i.ExpiresAt) && i.ExpiresAt.Sub(at) <= within
}
