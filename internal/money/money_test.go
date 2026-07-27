package money

import (
	"errors"
	"testing"
)

func TestCentavosToPesoString(t *testing.T) {
	tests := []struct {
		centavos int64
		expected string
	}{
		{2500, "₱25.00"},
		{12050, "₱120.50"},
		{0, "₱0.00"},
		{-500, "-₱5.00"},
		{123456789, "₱1,234,567.89"},
	}

	for _, tt := range tests {
		actual := CentavosToPesoString(tt.centavos)
		if actual != tt.expected {
			t.Errorf("CentavosToPesoString(%d) = %q, expected %q", tt.centavos, actual, tt.expected)
		}
	}
}

func TestParsePesoStringToCentavos(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		err      error
	}{
		{"25.00", 2500, nil},
		{"120.50", 12050, nil},
		{"₱120.50", 12050, nil},
		{"  ₱ 120.50 ", 12050, nil},
		{"120.5", 12050, nil},
		{"120", 12000, nil},
		{"1,234,567.89", 123456789, nil},
		{"invalid", 0, ErrInvalidAmount},
		{"12.345", 0, ErrInvalidAmount},
	}

	for _, tt := range tests {
		actual, err := ParsePesoStringToCentavos(tt.input)
		if tt.err != nil {
			if !errors.Is(err, tt.err) {
				t.Errorf("ParsePesoStringToCentavos(%q) expected error %v, got %v", tt.input, tt.err, err)
			}
		} else {
			if err != nil {
				t.Errorf("ParsePesoStringToCentavos(%q) unexpected error: %v", tt.input, err)
			}
			if actual != tt.expected {
				t.Errorf("ParsePesoStringToCentavos(%q) = %d, expected %d", tt.input, actual, tt.expected)
			}
		}
	}
}
