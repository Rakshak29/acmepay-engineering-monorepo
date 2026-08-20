package compliance

import (
	"strings"
)

type PCISanitizer struct{}

// MaskPAN sanitizes Primary Account Numbers (credit card numbers) for PCI-DSS compliance.
func (s *PCISanitizer) MaskPAN(pan string) string {
	clean := strings.ReplaceAll(pan, "-", "")
	if len(clean) < 13 {
		return "****"
	}
	return clean[:6] + "******" + clean[len(clean)-4:]
}
