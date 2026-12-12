// Package indicators expõe a API pública do Motor de Indicadores
// Econômico-Financeiros (MVP CRED-04: somente SELIC). Consumível por
// CRED-05 ou outro módulo; nenhuma rota HTTP nova faz parte deste MVP.
package indicators

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/providentia/digna/indicators_engine/internal/domain"
	"github.com/providentia/digna/indicators_engine/internal/repository"
	"github.com/providentia/digna/indicators_engine/internal/service"
)

// Indicator é o indicador econômico-financeiro (SELIC em centésimos de ponto
// percentual, regra 1 Anti-Float).
type Indicator = domain.Indicator

// IndicatorService é o serviço principal do módulo.
type IndicatorService = service.IndicatorService

// NewIndicatorService abre o cache SQLite dedicado do módulo (regra 2: não é
// central.db nem LifecycleManager) e monta o repositório BCB real por trás.
// dbPath é o caminho do arquivo de cache (ex.: "data/indicators_engine.db",
// já coberto pelo .gitignore do projeto).
func NewIndicatorService(dbPath string) (*service.IndicatorService, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("caminho do arquivo de cache de indicadores é obrigatório")
	}
	if dir := filepath.Dir(dbPath); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("criando diretório do cache de indicadores: %w", err)
		}
	}

	cache, err := repository.NewSQLiteCacheRepository(dbPath)
	if err != nil {
		return nil, err
	}

	bcb := repository.NewBCBSGSRepository("", 0, cache)
	return service.NewIndicatorService(bcb, cache), nil
}
