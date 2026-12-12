package governance

import (
	"time"

	"github.com/providentia/digna/core_lume/internal/domain"
	"github.com/providentia/digna/core_lume/internal/repository"
	"github.com/providentia/digna/core_lume/internal/service"
	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

type DecisionStatus string

const (
	StatusDraft    DecisionStatus = "DRAFT"
	StatusApproved DecisionStatus = "APPROVED"
	StatusRejected DecisionStatus = "REJECTED"
	StatusArchived DecisionStatus = "ARCHIVED"
)

type DecisionRecord struct {
	ID           int64
	Title        string
	ContentHash  string
	Status       DecisionStatus
	DecisionDate time.Time
	// CreatedAt é o momento do registro da ata no sistema (não a data real da
	// assembleia, que aconteceu fora do sistema e não é capturada hoje).
	CreatedAt time.Time
}

type Service struct {
	decisionService *service.DecisionService
}

func NewService(lm lifecycle.LifecycleManager) *Service {
	decisionRepo := repository.NewSQLiteDecisionRepository(lm)
	return &Service{
		decisionService: service.NewDecisionService(decisionRepo),
	}
}

func (s *Service) RecordDecision(entityID string, title string, content string) (string, error) {
	if title == "" {
		return "", service.ErrTitleEmpty
	}
	if content == "" {
		return "", service.ErrContentEmpty
	}

	return s.decisionService.RecordDecision(entityID, title, content)
}

func (s *Service) GetDecisionByHash(entityID string, hash string) (*DecisionRecord, error) {
	decision, err := s.decisionService.GetDecisionByHash(entityID, hash)
	if err != nil {
		return nil, err
	}

	return &DecisionRecord{
		ID:           decision.ID,
		Title:        decision.Title,
		ContentHash:  decision.ContentHash,
		Status:       DecisionStatus(decision.Status),
		DecisionDate: time.Time{},
	}, nil
}

// GetDecisionByID retorna a decisão registrada pelo ID numérico. Espelha
// exatamente GetDecisionByHash — inclusive o DecisionDate zerado: a data real
// da assembleia não é capturada hoje (limitação pré-existente do pacote) e
// nenhum método público a "corrige" sozinho, para não criar inconsistência
// entre os três métodos de consulta.
func (s *Service) GetDecisionByID(entityID string, id int64) (*DecisionRecord, error) {
	decision, err := s.decisionService.GetDecisionByID(entityID, id)
	if err != nil {
		return nil, err
	}

	return &DecisionRecord{
		ID:           decision.ID,
		Title:        decision.Title,
		ContentHash:  decision.ContentHash,
		Status:       DecisionStatus(decision.Status),
		DecisionDate: time.Time{},
	}, nil
}

// ListDecisions lista as decisões registradas pela entidade, da mais recente
// para a mais antiga, convertendo o domínio interno para o tipo público do
// pacote.
func (s *Service) ListDecisions(entityID string) ([]DecisionRecord, error) {
	decisions, err := s.decisionService.ListDecisions(entityID)
	if err != nil {
		return nil, err
	}

	records := make([]DecisionRecord, 0, len(decisions))
	for _, decision := range decisions {
		records = append(records, DecisionRecord{
			ID:           decision.ID,
			Title:        decision.Title,
			ContentHash:  decision.ContentHash,
			Status:       DecisionStatus(decision.Status),
			DecisionDate: time.Time{},
			CreatedAt:    decision.CreatedAt,
		})
	}

	return records, nil
}

func (s *Service) UpdateDecisionStatus(entityID string, decisionID int64, status DecisionStatus) error {
	return s.decisionService.UpdateDecisionStatus(entityID, decisionID, domain.DecisionStatus(status))
}
