// Package service orquestra a coleta do indicador com cache local: a própria
// chamada de leitura decide se o cache está velho (TTL de 24h) e busca de
// novo — coleta sob demanda, sem job agendado (simplificação deliberada de
// CRED-04 frente ao backlog). Depende apenas das interfaces de domínio
// (regra 4), nunca das implementações concretas.
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/providentia/digna/indicators_engine/internal/domain"
)

// ttlCacheSegundos é o TTL do cache local: 24h. SELIC só muda a cada reunião
// do Copom (~45 dias), então o valor nunca fica velho por mais de 24h
// enquanto houver alguém consultando.
const ttlCacheSegundos = int64(24 * 60 * 60)

// IndicatorService é a fachada do Motor de Indicadores para o MVP de SELIC.
type IndicatorService struct {
	repo  domain.SelicRepository
	cache domain.IndicatorCache
}

// NewIndicatorService monta o serviço sobre as duas interfaces de domínio.
func NewIndicatorService(repo domain.SelicRepository, cache domain.IndicatorCache) *IndicatorService {
	return &IndicatorService{repo: repo, cache: cache}
}

// GetSelic devolve a taxa SELIC meta atual (fonte: BCB SGS, série 432) já
// traduzida em uma frase de interpretação em linguagem simples — sem exigir
// que nenhum usuário humano digite esse dado (regra 6, critério de aceite
// original do backlog).
//
// Semântica (CRED-04 seção 4):
//   - cache fresco (menos de 24h) -> valor em cache, sem chamada externa;
//   - cache expirado ou ausente   -> coleta no BCB e atualização do cache;
//   - coleta falha + cache (mesmo expirado) -> valor em cache com aviso
//     explícito de possível desatualização;
//   - coleta falha + cache nenhum -> erro explícito, nunca valor inventado.
func (s *IndicatorService) GetSelic(ctx context.Context) (domain.Indicator, string, error) {
	cache, err := s.cache.Obter(ctx)
	if err != nil {
		return domain.Indicator{}, "", fmt.Errorf("lendo cache de indicadores: %w", err)
	}

	if cache != nil && s.fresca(cache) {
		return *cache, domain.Interpretar(*cache), nil
	}

	ind, err := s.repo.BuscarTaxaSELIC(ctx)
	if err != nil {
		if cache == nil {
			return domain.Indicator{}, "", fmt.Errorf("buscando SELIC no BCB sem cache disponível: %w", err)
		}
		return *cache, interpretacaoDesatualizada(*cache), nil
	}

	if err := s.cache.Salvar(ctx, ind); err != nil {
		return domain.Indicator{}, "", fmt.Errorf("salvando SELIC no cache: %w", err)
	}

	return ind, domain.Interpretar(ind), nil
}

// fresca decide se o indicador em cache ainda está dentro do TTL de 24h,
// comparando o instante local da coleta com o relógio atual.
func (s *IndicatorService) fresca(ind *domain.Indicator) bool {
	return time.Now().Unix()-ind.ColetadoEm < ttlCacheSegundos
}

// interpretacaoDesatualizada compõe a interpretação padrão com um aviso
// explícito de que o valor pode estar velho, citando a data da última coleta
// bem-sucedida. Texto determinístico, sem IA e sem jargão (regras 5 e 7).
func interpretacaoDesatualizada(ind domain.Indicator) string {
	ultimaColeta := time.Unix(ind.ColetadoEm, 0).Format("02/01/2006")
	return domain.Interpretar(ind) +
		" Atenção: este valor pode estar desatualizado — a última coleta com o Banco Central deu certo em " +
		ultimaColeta + "."
}
