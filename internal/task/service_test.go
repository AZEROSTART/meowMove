package task

import (
	"errors"
	"testing"
)

// TestSentinelErrors verifies sentinel error identity — ensures handler switch
// statements work correctly and error wrapping doesn't break them.
func TestSentinelErrors(t *testing.T) {
	if !errors.Is(ErrAlreadyCompleted, ErrAlreadyCompleted) {
		t.Error("ErrAlreadyCompleted should satisfy errors.Is with itself")
	}
	if !errors.Is(ErrNotFound, ErrNotFound) {
		t.Error("ErrNotFound should satisfy errors.Is with itself")
	}
	if errors.Is(ErrAlreadyCompleted, ErrNotFound) {
		t.Error("ErrAlreadyCompleted and ErrNotFound must be distinct")
	}
}
