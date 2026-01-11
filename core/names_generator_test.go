package core

import (
	"strings"
	"testing"
)

func TestGetRandomName(t *testing.T) {
	name := GetRandomName(0)
	if len(name) == 0 {
		t.Error("GetRandomName(0) returned empty string")
	}

	parts := strings.Split(name, "_")
	if len(parts) != 3 {
		t.Errorf("Expected 3 parts, got %d for name %s", len(parts), name)
	}

	nameRetry := GetRandomName(1)
	if len(nameRetry) == 0 {
		t.Error("GetRandomName(1) returned empty string")
	}
	partsRetry := strings.Split(nameRetry, "_")
	if len(partsRetry) != 4 {
		t.Errorf("Expected 4 parts, got %d for name %s", len(partsRetry), nameRetry)
	}
}
