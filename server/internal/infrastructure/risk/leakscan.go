package risk

import (
	"regexp"
	"strings"
)

// More specific patterns first so sk-ant- / sk-proj- are not swallowed by sk-.
var leakKinds = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"anthropic_sk", regexp.MustCompile(`(?i)\bsk-ant-[a-z0-9_\-]{16,}\b`)},
	{"openai_sk_proj", regexp.MustCompile(`(?i)\bsk-proj-[a-z0-9_\-]{16,}\b`)},
	{"openai_sk", regexp.MustCompile(`(?i)\bsk-[a-z0-9_\-]{16,}\b`)},
	{"aws_akia", regexp.MustCompile(`(?i)\bAKIA[0-9A-Z]{16}\b`)},
}

// FindSecretLeak reports whether text looks like it embeds a provider API key (S-04).
// Returns a redacted pattern name only — never the matched secret.
func FindSecretLeak(text string) (kind string, found bool) {
	if strings.TrimSpace(text) == "" {
		return "", false
	}
	for _, p := range leakKinds {
		if p.re.MatchString(text) {
			return p.kind, true
		}
	}
	return "", false
}
