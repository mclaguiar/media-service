package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// ResolveConfigPath resolve o caminho do arquivo de configuração
// Tenta múltiplas estratégias:
// 1. Se for absoluto, retorna diretamente
// 2. Tenta caminho relativo atual
// 3. Procura pela raiz do projeto (go.mod) e tenta a partir de lá
func ResolveConfigPath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}

	// Tentar caminho relativo atual
	if _, err := os.Stat(path); err == nil {
		absPath, _ := filepath.Abs(path)
		return absPath
	}

	// Tentar encontrar a raiz do projeto
	wd, err := os.Getwd()
	if err == nil {
		currentDir := wd
		for i := 0; i < 10; i++ { // Limitar a 10 níveis para evitar loop infinito
			goModPath := filepath.Join(currentDir, "go.mod")
			if _, err := os.Stat(goModPath); err == nil {
				// Encontrou a raiz do projeto
				projectPath := filepath.Join(currentDir, path)
				if strings.HasPrefix(path, "./") {
					projectPath = filepath.Join(currentDir, path[2:])
				}
				if _, err := os.Stat(projectPath); err == nil {
					absPath, _ := filepath.Abs(projectPath)
					return absPath
				}
				break
			}
			parent := filepath.Dir(currentDir)
			if parent == currentDir {
				break // Chegou à raiz do sistema de arquivos
			}
			currentDir = parent
		}
	}

	return ""
}

