package entity

import "time"

// FXRate is a platform-managed FX quote. RateE6 means 1 source = RateE6/1e6 target.
type FXRate struct {
	ID            string
	Source        string
	Target        string
	RateE6        int64
	EffectiveFrom time.Time
	EffectiveTo   time.Time // zero = open-ended
}
