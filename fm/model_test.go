package fm

import (
	"errors"
	"testing"
)

func TestDefaultModelAvailability(t *testing.T) {
	m := DefaultModel()
	if m == nil || m.ref == nil {
		t.Fatal("DefaultModel returned a nil model ref")
	}

	ok, err := m.IsAvailable()
	switch {
	case ok && err != nil:
		t.Fatalf("IsAvailable returned both available=true and error: %v", err)
	case !ok && err == nil:
		t.Fatal("IsAvailable returned available=false with a nil error")
	}

	if !ok {
		// The error must be one of the documented availability sentinels.
		switch {
		case errors.Is(err, ErrAppleIntelligenceNotEnabled),
			errors.Is(err, ErrDeviceNotEligible),
			errors.Is(err, ErrModelNotReady),
			errors.Is(err, ErrUnknownAvailability):
		default:
			t.Errorf("IsAvailable error is not a known sentinel: %v", err)
		}
		t.Logf("model unavailable on this machine: %v (integration tests will skip)", err)
	}
}

func TestNewModelMatchesDefault(t *testing.T) {
	m := NewModel(UseCaseGeneral, GuardrailsDefault)
	if m == nil || m.ref == nil {
		t.Fatal("NewModel returned a nil model ref")
	}
	// Availability must be consistent regardless of how the model was built.
	ok1, err1 := m.IsAvailable()
	ok2, err2 := DefaultModel().IsAvailable()
	if ok1 != ok2 {
		t.Errorf("NewModel availability = %v (err %v), DefaultModel = %v (err %v)", ok1, err1, ok2, err2)
	}
}
