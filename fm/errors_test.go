package fm

import (
	"errors"
	"testing"
)

func TestModelErrorMessages(t *testing.T) {
	tests := []struct {
		status int
		want   string
	}{
		{1, "Apple Intelligence not available"},
		{2, "device not eligible for Apple Intelligence"},
		{3, "Apple Intelligence not enabled in Settings"},
		{4, "Apple Intelligence model not ready (still downloading)"},
		{7, "rate limited — Apple Intelligence CLI rate limit reached"},
		{10, `invalid schema — check that field type names are lowercase (e.g. "string", "integer", "boolean")`},
		{0, "Foundation Models error (status 0)"},
		{999, "Foundation Models error (status 999)"},
	}
	for _, tt := range tests {
		err := &ModelError{Status: tt.status}
		if got := err.Error(); got != tt.want {
			t.Errorf("ModelError{Status: %d}.Error()\n got: %q\nwant: %q", tt.status, got, tt.want)
		}
	}
}

func TestSentinelErrorsDistinct(t *testing.T) {
	sentinels := []error{
		ErrAppleIntelligenceNotEnabled,
		ErrDeviceNotEligible,
		ErrModelNotReady,
		ErrUnknownAvailability,
		ErrModelUnavailable,
		ErrTooManyTools,
	}
	for i, a := range sentinels {
		if a == nil || a.Error() == "" {
			t.Errorf("sentinel %d is nil or has an empty message", i)
		}
		for j, b := range sentinels {
			if i != j && errors.Is(a, b) {
				t.Errorf("sentinel errors %q and %q are not distinct", a, b)
			}
		}
	}
}
