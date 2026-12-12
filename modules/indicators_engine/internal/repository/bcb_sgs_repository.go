// Package repository implementa os adaptadores de E/S do Motor de Indicadores:
// a coleta real da taxa SELIC no BCB SGS (HTTP) e o cache local em SQLite
// dedicado do módulo (regra 2: não é central.db nem LifecycleManager, pois
// SELIC é dado público de mercado, sem vínculo com entidade nem relação
// inter-tenant — mesmo padrão de sql.Open direto já usado em
// modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go).
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/providentia/digna/indicators_engine/internal/domain"
)

const (
	baseURLPadraoBCB    = "https://api.bcb.gov.br"
	timeoutPadraoBCB    = 10 * time.Second
	caminhoSerieSELIC   = "/dados/serie/bcdata.sgs.432/dados/ultimos/1?formato=json"
	maxRespostaBCBBytes = 1 << 20 // 1 MiB: resposta esperada tem ~60 bytes; corpo maior é suspeito
)

// CallLogger registra chamadas externas em tabela própria de log, espelhando
// o padrão de modules/integrations/internal/repository/mock.go: nunca
// silenciar falha. Implementado pelo cache SQLite deste módulo; testes usam
// fake.
type CallLogger interface {
	RegistrarChamadaBCB(ctx context.Context, status string, detalhe string) error
}

// BCBSGSRepository implementa domain.SelicRepository via HTTP real.
type BCBSGSRepository struct {
	baseURL string
	client  *http.Client
	logger  CallLogger
}

// NewBCBSGSRepository cria o repositório do BCB. baseURL vazio cai no padrão
// oficial (https://api.bcb.gov.br); timeout <= 0 cai no padrão de 10s. O
// logger é opcional (nil = sem registro de log).
func NewBCBSGSRepository(baseURL string, timeout time.Duration, logger CallLogger) *BCBSGSRepository {
	if baseURL == "" {
		baseURL = baseURLPadraoBCB
	}
	if timeout <= 0 {
		timeout = timeoutPadraoBCB
	}
	return &BCBSGSRepository{
		baseURL: baseURL,
		client:  &http.Client{Timeout: timeout},
		logger:  logger,
	}
}

// bcbAmostra é o formato observado na resposta do BCB SGS (confirmado
// empiricamente em 12/12/2026 pelo orquestrador, ver CRED-04 seção 4):
// [{"data":"27/01/2027","valor":"13.75"}].
type bcbAmostra struct {
	Data  string `json:"data"`
	Valor string `json:"valor"`
}

// BuscarTaxaSELIC consulta a série 432 (Meta Selic definida pelo Copom) e
// devolve o último valor publicado. Qualquer desvio de formato é erro
// explícito (CRED-04 seção 7: BLOQUEIO, nunca adaptar o parser por conta
// própria). Toda tentativa é registrada no log de chamadas externas.
func (r *BCBSGSRepository) BuscarTaxaSELIC(ctx context.Context) (domain.Indicator, error) {
	ind, err := r.buscar(ctx)
	if r.logger == nil {
		return ind, err
	}

	status := "SUCCESS"
	detalhe := fmt.Sprintf("taxa_centesimos=%d data_referencia=%s", ind.TaxaCentesimos, ind.DataReferencia)
	if err != nil {
		status = "ERROR"
		detalhe = err.Error()
	}
	if logErr := r.logger.RegistrarChamadaBCB(ctx, status, detalhe); logErr != nil {
		err = errors.Join(err, fmt.Errorf("registrando log da chamada BCB: %w", logErr))
	}
	return ind, err
}

func (r *BCBSGSRepository) buscar(ctx context.Context) (domain.Indicator, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.baseURL+caminhoSerieSELIC, nil)
	if err != nil {
		return domain.Indicator{}, fmt.Errorf("montando requisição ao BCB SGS: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return domain.Indicator{}, fmt.Errorf("chamando BCB SGS: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return domain.Indicator{}, fmt.Errorf("BCB SGS retornou status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRespostaBCBBytes))
	if err != nil {
		return domain.Indicator{}, fmt.Errorf("lendo resposta do BCB SGS: %w", err)
	}

	var amostras []bcbAmostra
	if err := json.Unmarshal(body, &amostras); err != nil {
		return domain.Indicator{}, fmt.Errorf("decodificando resposta do BCB SGS: %w", err)
	}
	if len(amostras) != 1 {
		return domain.Indicator{}, fmt.Errorf("BCB SGS retornou %d amostras, esperado 1", len(amostras))
	}

	taxa, err := domain.ParseTaxaSELIC(amostras[0].Valor)
	if err != nil {
		return domain.Indicator{}, fmt.Errorf("formato inesperado do BCB SGS (não adaptar o parser por conta própria — ver CRED-04 seção 7): %w", err)
	}

	return domain.Indicator{
		TaxaCentesimos: taxa,
		DataReferencia: amostras[0].Data,
		ColetadoEm:     time.Now().Unix(),
		Fonte:          domain.FonteBCBSGS,
	}, nil
}
