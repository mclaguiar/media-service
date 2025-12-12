package utils

// DerefInt retorna o valor de um ponteiro int, ou 0 se nil
func DerefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// DerefString retorna o valor de um ponteiro string, ou "" se nil
func DerefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// DerefInt64 retorna o valor de um ponteiro int64, ou 0 se nil
func DerefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

