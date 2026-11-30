package policy

func IsRetryableStatus(code int) bool {
	return code >= 500 || code == 429
}
