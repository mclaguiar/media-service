package utils

import "strings"

// NormalizeString normaliza uma string para lowercase e remove espaços
func NormalizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ToCamelCase converte uma string para camelCase
// Ex: "HelloWorld" -> "helloWorld", "HELLO" -> "hELLO"
func ToCamelCase(s string) string {
	if s == "" {
		return s
	}
	// Se já está em camelCase ou começa com minúscula, manter
	if len(s) > 0 && s[0] >= 'a' && s[0] <= 'z' {
		return s
	}
	// Converter primeira letra para minúscula
	if len(s) > 0 {
		return strings.ToLower(string(s[0])) + s[1:]
	}
	return s
}

// SanitizeFilename sanitiza um nome de arquivo removendo caracteres problemáticos
func SanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	// Adicionar mais sanitizações se necessário
	return name
}

// TrimQuotes remove aspas simples ou duplas do início e fim de uma string
func TrimQuotes(s string) string {
	s = strings.Trim(s, "\"'")
	return s
}

