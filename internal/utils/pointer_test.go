package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDerefInt(t *testing.T) {
	tests := []struct {
		name     string
		input    *int
		expected int
	}{
		{"nil pointer", nil, 0},
		{"zero value", intPtr(0), 0},
		{"positive value", intPtr(42), 42},
		{"negative value", intPtr(-10), -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DerefInt(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDerefString(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected string
	}{
		{"nil pointer", nil, ""},
		{"empty string", stringPtr(""), ""},
		{"non-empty string", stringPtr("hello"), "hello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DerefString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDerefInt64(t *testing.T) {
	tests := []struct {
		name     string
		input    *int64
		expected int64
	}{
		{"nil pointer", nil, 0},
		{"zero value", int64Ptr(0), 0},
		{"positive value", int64Ptr(1234567890), 1234567890},
		{"negative value", int64Ptr(-9876543210), -9876543210},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DerefInt64(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Helpers para criar pointers
func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}

func int64Ptr(i int64) *int64 {
	return &i
}
