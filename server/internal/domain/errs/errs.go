package errs

import "errors"

var (
	ErrInvalidAPIKey      = errors.New("invalid_api_key")
	ErrInvalidModel       = errors.New("invalid_model")
	ErrNoAvailableChannel = errors.New("no_available_channel")
	ErrStreamUnsupported  = errors.New("stream_unsupported")
	ErrUpstream           = errors.New("upstream_error")
	ErrRateLimitExceeded  = errors.New("rate_limit_exceeded")
	ErrInsufficientQuota  = errors.New("insufficient_quota")
)
