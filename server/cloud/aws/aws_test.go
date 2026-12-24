package aws

import (
	"errors"
	"testing"
)

// A missing or empty "cloud.config" must produce a clear validation error,
// not a panic, now that the generic config validation leaves the check to
// the provider.
func TestValidateConfigWithoutConfigReportsMissingRegion(t *testing.T) {
	for name, cfg := range map[string]map[string]any{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			err := ValidateConfig(cfg, true)
			if !errors.Is(err, ErrMissingRegion) {
				t.Fatalf("expected ErrMissingRegion, got %v", err)
			}
		})
	}
}
