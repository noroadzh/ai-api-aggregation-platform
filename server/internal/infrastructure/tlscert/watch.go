package tlscert

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
)

// NotAfter parses the first CERTIFICATE block in a PEM file.
func NotAfter(path string) (time.Time, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, err
	}
	var block *pem.Block
	rest := b
	for {
		block, rest = pem.Decode(rest)
		if block == nil {
			return time.Time{}, fmt.Errorf("no certificate PEM in %s", path)
		}
		if block.Type == "CERTIFICATE" {
			break
		}
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, err
	}
	return cert.NotAfter.UTC(), nil
}

// Watch emits cert_expiring_soon / cert_expired on start and every interval.
func Watch(path string, warnBefore time.Duration, interval time.Duration, alerter port.Alerter) {
	if path == "" || alerter == nil {
		return
	}
	if warnBefore <= 0 {
		warnBefore = 30 * 24 * time.Hour
	}
	if interval <= 0 {
		interval = 12 * time.Hour
	}
	emit := func() {
		na, err := NotAfter(path)
		if err != nil {
			alerter.Notify(entity.AlertEvent{
				Type: "cert_read_error", Severity: "warning",
				Message: err.Error(), Target: path,
			})
			return
		}
		now := time.Now().UTC()
		if now.After(na) {
			alerter.Notify(entity.AlertEvent{
				Type: "cert_expired", Severity: "critical",
				Message: "TLS certificate expired", Target: path,
				Meta: map[string]any{"not_after": na.Format(time.RFC3339)},
			})
			return
		}
		if na.Sub(now) <= warnBefore {
			alerter.Notify(entity.AlertEvent{
				Type: "cert_expiring_soon", Severity: "warning",
				Message: "TLS certificate expires within warn window", Target: path,
				Meta: map[string]any{"not_after": na.Format(time.RFC3339)},
			})
		}
	}
	emit()
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for range t.C {
			emit()
		}
	}()
}
