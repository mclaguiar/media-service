package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single word lowercase", "hello", "hello"},
		{"single word uppercase", "Hello", "hello"},
		{"PascalCase", "HelloWorld", "helloWorld"},
		{"ALL CAPS", "HELLO", "hELLO"}, // Apenas primeira letra vira minúscula
		{"empty", "", ""},
		{"single char", "a", "a"},
		{"single char uppercase", "A", "a"},
		// ToCamelCase apenas converte primeira letra para minúscula se começar com maiúscula
		// Não processa espaços, underscores, etc.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToCamelCase(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"normal filename", "image.jpg", "image.jpg"},
		{"with spaces", "my image.jpg", "my_image.jpg"},
		{"multiple spaces", "my  image.jpg", "my__image.jpg"},
		{"with special chars", "image@#$%.jpg", "image@#$%.jpg"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeFilename(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTrimQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"double quotes", `"hello"`, "hello"},
		{"single quotes", `'hello'`, "hello"},
		{"no quotes", "hello", "hello"},
		{"only opening", `"hello`, `hello`}, // TrimQuotes remove aspas de ambos os lados se presentes
		{"only closing", `hello"`, `hello`}, // TrimQuotes remove aspas de ambos os lados se presentes
		{"empty", "", ""},
		{"quoted empty", `""`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TrimQuotes(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNormalizeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercase", "hello", "hello"},
		{"uppercase", "HELLO", "hello"},
		{"mixed case", "HeLLo", "hello"},
		{"with spaces", "  Hello World  ", "hello world"},
		{"with tabs", "\tHello\tWorld\t", "hello\tworld"}, // Tabs são preservados, apenas espaços são normalizados
		{"empty", "", ""},
		{"only spaces", "   ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
