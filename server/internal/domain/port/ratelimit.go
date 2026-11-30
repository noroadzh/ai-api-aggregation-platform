package port

type RateLimiter interface {
	Allow(keyID string) bool
}
