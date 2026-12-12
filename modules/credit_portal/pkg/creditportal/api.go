// Package creditportal expõe a API pública do Portal de Oportunidades
// (CRED-05, RF-20): avaliação do perfil de elegibilidade (CRED-02) contra os
// 3 programas prioritários do MVP, com ranqueamento por custo efetivo usando
// a SELIC do Motor de Indicadores (CRED-04) quando aplicável.
//
// O módulo não importa nenhum outro módulo Digna — depende só de tipos
// próprios e da interface SelicProvider, implementada pela camada de
// integração do consumidor (tradução em modules/ui_web).
package creditportal

import (
	"context"

	"github.com/providentia/digna/credit_portal/internal/domain"
)

// PerfilEntrada é a entrada do matching (alias do tipo de domínio).
type PerfilEntrada = domain.PerfilEntrada

// ResultadoMatch é o resultado da avaliação de um programa (alias).
type ResultadoMatch = domain.ResultadoMatch

// ItemChecklist é um item do checklist fixo de documentos (alias).
type ItemChecklist = domain.ItemChecklist

// SelicProvider é a fonte da taxa SELIC (centésimos de ponto percentual —
// 1375 = 13,75% ao ano), normalmente o Motor de Indicadores de CRED-04.
// dataReferencia é a data de referência da taxa, para exibição.
type SelicProvider interface {
	TaxaSELICCentesimos(ctx context.Context) (taxa int64, dataReferencia string, err error)
}

// MatchingService avalia o perfil contra o catálogo de programas e devolve
// os resultados ranqueados por custo efetivo.
type MatchingService struct {
	selic SelicProvider
}

// NewMatchingService monta o serviço. selic pode ser nil (ou falhar na
// hora): nesse caso os programas que dependem da taxa aparecem como
// elegíveis sem custo calculável — nunca bloqueia o resultado inteiro por
// falha externa.
func NewMatchingService(selic SelicProvider) *MatchingService {
	return &MatchingService{selic: selic}
}

// Match avalia os 3 programas do catálogo para o perfil e devolve os
// resultados ranqueados (elegível com custo < elegível sem custo < não
// elegível). A SELIC só é consultada quando algum programa precisa dela
// para este perfil; falha na consulta degrada só o custo, nunca a avaliação.
func (m *MatchingService) Match(ctx context.Context, perfil PerfilEntrada) ([]ResultadoMatch, error) {
	var taxa *int64
	if m.selic != nil && domain.PrecisaTaxaSelic(perfil) {
		taxaConsultada, _, err := m.selic.TaxaSELICCentesimos(ctx)
		if err == nil {
			taxa = &taxaConsultada
		}
	}
	return domain.Ranquear(domain.AvaliarTodos(perfil, taxa)), nil
}
