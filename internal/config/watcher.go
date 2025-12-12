package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"media-service/internal/utils"
)

// ConfigWatcher monitora arquivos de configuração e recarrega quando detectar mudanças
type ConfigWatcher struct {
	config              *Config
	transformationsPath string
	entitiesPath        string
	authConfigPath      string
	tenantConfigPath    string
	stopCh              chan struct{}

	// Cache de timestamps para detectar mudanças
	transformationsModTime time.Time
	entitiesModTime        time.Time
	authConfigModTime      time.Time
	tenantConfigModTime    time.Time
}

// NewConfigWatcher cria um novo watcher para monitorar arquivos de configuração
func NewConfigWatcher(cfg *Config) *ConfigWatcher {
	transformationsPath := os.Getenv("TRANSFORMATIONS_CONFIG_PATH")
	entitiesPath := os.Getenv("ENTITIES_CONFIG_PATH")
	authConfigPath := os.Getenv("AUTH_CONFIG_PATH")
	tenantConfigPath := os.Getenv("TENANT_CONFIG_PATH")

	watcher := &ConfigWatcher{
		config:              cfg,
		transformationsPath: transformationsPath,
		entitiesPath:        entitiesPath,
		authConfigPath:      authConfigPath,
		tenantConfigPath:    tenantConfigPath,
		stopCh:              make(chan struct{}),
	}

	// Inicializar timestamps iniciais
	if transformationsPath != "" {
		if absPath := utils.ResolveConfigPath(transformationsPath); absPath != "" {
			if info, err := os.Stat(absPath); err == nil {
				watcher.transformationsModTime = info.ModTime()
			}
		}
	}

	if entitiesPath != "" {
		if absPath := utils.ResolveConfigPath(entitiesPath); absPath != "" {
			if info, err := os.Stat(absPath); err == nil {
				watcher.entitiesModTime = info.ModTime()
			}
		}
	}

	if authConfigPath != "" {
		if absPath := utils.ResolveConfigPath(authConfigPath); absPath != "" {
			if info, err := os.Stat(absPath); err == nil {
				watcher.authConfigModTime = info.ModTime()
			}
		}
	}

	if tenantConfigPath != "" {
		if absPath := utils.ResolveConfigPath(tenantConfigPath); absPath != "" {
			if info, err := os.Stat(absPath); err == nil {
				watcher.tenantConfigModTime = info.ModTime()
			}
		}
	}

	return watcher
}

// Start inicia o monitoramento de arquivos de configuração
// Verifica mudanças a cada intervalo especificado (padrão: 2 segundos)
func (w *ConfigWatcher) Start(ctx context.Context, checkInterval time.Duration) {
	if checkInterval <= 0 {
		checkInterval = 2 * time.Second
	}

	// Se não há arquivos para monitorar, não fazer nada
	if w.transformationsPath == "" && w.entitiesPath == "" && w.authConfigPath == "" && w.tenantConfigPath == "" {
		return
	}

	go w.watchLoop(ctx, checkInterval)
}

// Stop para o monitoramento
func (w *ConfigWatcher) Stop() {
	close(w.stopCh)
}

// watchLoop executa o loop de verificação de mudanças
func (w *ConfigWatcher) watchLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.checkAndReload()
		}
	}
}

// checkAndReload verifica se os arquivos foram modificados e recarrega se necessário
func (w *ConfigWatcher) checkAndReload() {
	// Verificar transformações
	if w.transformationsPath != "" {
		if w.checkFileChanged(w.transformationsPath, &w.transformationsModTime) {
			if err := w.reloadTransformations(); err != nil {
				log.Printf("Erro ao recarregar transformações: %v", err)
			} else {
				log.Printf("Transformações recarregadas com sucesso")
			}
		}
	}

	// Verificar entidades
	if w.entitiesPath != "" {
		if w.checkFileChanged(w.entitiesPath, &w.entitiesModTime) {
			if err := w.reloadEntities(); err != nil {
				log.Printf("Erro ao recarregar configuração de entidades: %v", err)
			} else {
				log.Printf("Configuração de entidades recarregada com sucesso")
			}
		}
	}

	// Verificar autenticação
	if w.authConfigPath != "" {
		if w.checkFileChanged(w.authConfigPath, &w.authConfigModTime) {
			if err := w.reloadAuthConfig(); err != nil {
				log.Printf("Erro ao recarregar configuração de autenticação: %v", err)
			} else {
				log.Printf("Configuração de autenticação recarregada com sucesso")
			}
		}
	}

	// Verificar tenant
	if w.tenantConfigPath != "" {
		if w.checkFileChanged(w.tenantConfigPath, &w.tenantConfigModTime) {
			if err := w.reloadTenantConfig(); err != nil {
				log.Printf("Erro ao recarregar configuração de tenant: %v", err)
			} else {
				log.Printf("Configuração de tenant recarregada com sucesso")
			}
		}
	}
}

// checkFileChanged verifica se um arquivo foi modificado
// Retorna true se o arquivo foi modificado e atualiza o modTime
func (w *ConfigWatcher) checkFileChanged(path string, lastModTime *time.Time) bool {
	absPath := utils.ResolveConfigPath(path)
	if absPath == "" {
		return false
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return false
	}

	currentModTime := info.ModTime()
	if currentModTime.After(*lastModTime) {
		*lastModTime = currentModTime
		return true
	}

	return false
}

// reloadTransformations recarrega as transformações de forma thread-safe
func (w *ConfigWatcher) reloadTransformations() error {
	transformations, err := LoadTransformations()
	if err != nil {
		return fmt.Errorf("erro ao recarregar transformações: %w", err)
	}

	// Atualizar de forma thread-safe usando o mutex do Config
	w.config.mu.Lock()
	w.config.Transformations = transformations
	w.config.mu.Unlock()

	return nil
}

// reloadEntities recarrega a configuração de entidades de forma thread-safe
func (w *ConfigWatcher) reloadEntities() error {
	entitiesConfigPath := os.Getenv("ENTITIES_CONFIG_PATH")
	entitiesConfigJSON := os.Getenv("ENTITIES_CONFIG")

	entitiesConfig, err := LoadEntitiesConfig(entitiesConfigPath, entitiesConfigJSON)
	if err != nil {
		return fmt.Errorf("erro ao recarregar configuração de entidades: %w", err)
	}

	// Atualizar de forma thread-safe usando o mutex do Config
	w.config.mu.Lock()
	w.config.EntitiesConfig = entitiesConfig
	w.config.mu.Unlock()

	return nil
}

// reloadAuthConfig recarrega a configuração de autenticação de forma thread-safe
func (w *ConfigWatcher) reloadAuthConfig() error {
	authConfigPath := os.Getenv("AUTH_CONFIG_PATH")
	authConfigJSON := os.Getenv("AUTH_CONFIG")

	authConfig, err := LoadAuthConfig(authConfigPath, authConfigJSON)
	if err != nil {
		return fmt.Errorf("erro ao recarregar configuração de autenticação: %w", err)
	}

	// Atualizar de forma thread-safe usando o mutex do Config
	w.config.mu.Lock()
	w.config.AuthConfig = authConfig
	w.config.mu.Unlock()

	return nil
}

// reloadTenantConfig recarrega a configuração de tenant de forma thread-safe
func (w *ConfigWatcher) reloadTenantConfig() error {
	tenantConfigPath := os.Getenv("TENANT_CONFIG_PATH")
	tenantConfigJSON := os.Getenv("TENANT_CONFIG")

	tenantConfig, err := LoadTenantConfig(tenantConfigPath, tenantConfigJSON)
	if err != nil {
		return fmt.Errorf("erro ao recarregar configuração de tenant: %w", err)
	}

	// Atualizar de forma thread-safe usando o mutex do Config
	w.config.mu.Lock()
	w.config.TenantConfig = tenantConfig
	w.config.mu.Unlock()

	return nil
}
