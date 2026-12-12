// Package distribution expõe a API pública do módulo de distribuição de sobras
package distribution

import (
	"github.com/providentia/digna/core_lume/pkg/governance"
	"github.com/providentia/digna/distribution/internal/domain"
	"github.com/providentia/digna/distribution/internal/repository"
	"github.com/providentia/digna/distribution/internal/service"
	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
	"github.com/providentia/digna/reporting/pkg/surplus"
)

// Tipos exportados
type (
	Distribution       = domain.Distribution
	DistributionStatus = domain.DistributionStatus
	DistributionMember = domain.DistributionMember
	SurplusCalculation = domain.SurplusCalculation
	MemberCalculation  = domain.MemberCalculation
	LedgerEntry        = domain.LedgerEntry
	Posting            = domain.Posting
)

// Status constants
const (
	StatusCalculated      = domain.StatusCalculated
	StatusPendingApproval = domain.StatusPendingApproval
	StatusApproved        = domain.StatusApproved
	StatusExecuted        = domain.StatusExecuted
	StatusRejected        = domain.StatusRejected
)

// Service exportado
type DistributionService = service.DistributionService

// NewDistributionService cria novo serviço. Segue a convenção do projeto
// (ui_web/governance_handler.go): governance.NewService(lm) é construído
// dentro do construtor do consumidor, recebendo apenas o lifecycle.LifecycleManager —
// os métodos de governança recebem entityID por chamada. As decisões de
// assembleia passam a vir do governance.Service real (SQLite, GOV-01) via
// GovernanceAssemblyRepository; a persistência do módulo distribution em si
// (MockDistributionRepository) permanece em memória — backlog ING-11.
func NewDistributionService(lm lifecycle.LifecycleManager, entityID string, calculator *surplus.Calculator) *DistributionService {
	distRepo := repository.NewMockDistributionRepository()
	govService := governance.NewService(lm)
	assemblyRepo := repository.NewGovernanceAssemblyRepository(govService, entityID)
	return service.NewDistributionService(distRepo, assemblyRepo, calculator)
}

// Erros exportados
var (
	ErrInvalidSurplus  = service.ErrInvalidSurplus
	ErrPendingDecision = service.ErrPendingDecision
	ErrAlreadyExecuted = service.ErrAlreadyExecuted
)
