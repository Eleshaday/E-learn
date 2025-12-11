package random

import "testing"

func TestNumericOTP(t *testing.T) {
	code, err := NumericOTP(6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("expected length 6, got %d", len(code))
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("expected digits only, got %q", ch)
		}
	}
}

func TestNumericOTPInvalidLength(t *testing.T) {
	if _, err := NumericOTP(0); err == nil {
		t.Fatal("expected error for non-positive length")
	}
}


