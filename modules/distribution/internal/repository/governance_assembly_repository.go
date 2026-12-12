// Package repository implementa repositórios para distribuição
// Facilita testes e pode ser substituído por implementação real em SQLite
package repository

import (
	"context"

	"github.com/providentia/digna/core_lume/pkg/governance"
	"github.com/providentia/digna/distribution/internal/domain"
)

// AssemblyDecisionLookup é a inversão de dependência mínima: distribution
// precisa apenas consultar uma decisão de assembleia pelo ID, não toda a API
// de governança nem o tipo concreto *governance.Service. O contrato é o mesmo
// de governance.Service.GetDecisionByID: erro quando a decisão não existir
// (não se retorna (nil, nil)).
type AssemblyDecisionLookup interface {
	GetDecisionByID(entityID string, id int64) (*governance.DecisionRecord, error)
}

// GovernanceAssemblyRepository implementa domain.AssemblyRepository sobre o
// governance.Service real do core_lume, cujas decisões são persistidas em
// SQLite desde o GOV-01. Ele elimina o tipo paralelo antes definido neste
// módulo (decisões só em memória, duplicando conceitualmente a governança).
type GovernanceAssemblyRepository struct {
	lookup   AssemblyDecisionLookup
	entityID string
}

// NewGovernanceAssemblyRepository cria o adaptador. O entityID é capturado na
// construção (padrão do projeto: governance.NewService(lm) construído dentro
// do construtor do consumidor, com entityID por chamada nos métodos de
// governança — aqui a entidade é fixa do ponto de vista do consumidor).
func NewGovernanceAssemblyRepository(lookup AssemblyDecisionLookup, entityID string) *GovernanceAssemblyRepository {
	return &GovernanceAssemblyRepository{
		lookup:   lookup,
		entityID: entityID,
	}
}

// FindByID traduz governance.DecisionRecord → domain.AssemblyDecision.
func (r *GovernanceAssemblyRepository) FindByID(ctx context.Context, id int64) (*domain.AssemblyDecision, error) {
	record, err := r.lookup.GetDecisionByID(r.entityID, id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		// Defesa contra implementações de AssemblyDecisionLookup que violem o
		// contrato da interface (retornar nil, nil): evita nil pointer
		// dereference no consumidor do domain.AssemblyDecision.
		return nil, nil
	}

	// Content é sempre "": governance.Service nunca persiste o texto completo
	// da decisão, apenas o ContentHash (ver RecordDecision em
	// core_lume/internal/service/decision_service.go — o content é usado só
	// para calcular o hash, nunca gravado). Nenhum código de produção em
	// distribution lê .Content hoje; quem precisar do texto deve consultá-lo
	// pela fonte original.
	//
	// DecisionDate herda a limitação pré-existente de governance.Service
	// (GetDecisionByHash e ListDecisions já retornam o campo zerado): a data
	// real da assembleia não é capturada hoje. Aqui o valor vem direto do
	// record, que é sempre zero — a correção do campo não cabe neste
	// adaptador, seria inconsistente com os outros métodos do pacote.
	return &domain.AssemblyDecision{
		ID:           record.ID,
		EntityID:     r.entityID,
		Title:        record.Title,
		Content:      "",
		Status:       string(record.Status),
		DecisionDate: record.DecisionDate,
	}, nil
}
