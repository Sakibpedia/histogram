package main

import (
	"strings"
	"testing"
)

func TestHistogramBinsValues(t *testing.T) {
	lines := histogram([]float64{1, 1, 2, 3, 3, 3}, 3)
	if len(lines) != 3 {
		t.Fatalf("expected 3 bins, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "#") {
		t.Fatalf("expected a bar in first bin: %q", lines[0])
	}
}

func TestHistogramEmpty(t *testing.T) {
	if histogram(nil, 5) != nil {
		t.Fatal("empty input should produce no lines")
	}
}
