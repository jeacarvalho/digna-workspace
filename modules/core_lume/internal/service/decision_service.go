package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/providentia/digna/core_lume/internal/domain"
	"github.com/providentia/digna/core_lume/internal/repository"
)

var (
	ErrTitleEmpty   = errors.New("title cannot be empty")
	ErrContentEmpty = errors.New("content cannot be empty")
)

type DecisionService struct {
	decisionRepo repository.DecisionRepository
}

func NewDecisionService(decisionRepo repository.DecisionRepository) *DecisionService {
	return &DecisionService{
		decisionRepo: decisionRepo,
	}
}

func (s *DecisionService) RecordDecision(entityID, title, content string) (string, error) {
	if title == "" {
		return "", ErrTitleEmpty
	}
	if content == "" {
		return "", ErrContentEmpty
	}

	contentHash := generateHash(content, entityID)

	decision := &domain.Decision{
		EntityID:    entityID,
		Title:       title,
		Content:     content,
		ContentHash: contentHash,
		Status:      domain.StatusDraft,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := s.decisionRepo.Save(decision)
	if err != nil {
		return "", fmt.Errorf("failed to save decision: %w", err)
	}

	return contentHash, nil
}

func (s *DecisionService) GetDecisionByHash(entityID, hash string) (*domain.Decision, error) {
	return s.decisionRepo.FindByHash(entityID, hash)
}

// GetDecisionByID retorna a decisão registrada pelo ID numérico. Espelha
// GetDecisionByHash; o entityID seleciona o banco da entidade (isolamento por
// banco, não por coluna).
func (s *DecisionService) GetDecisionByID(entityID string, decisionID int64) (*domain.Decision, error) {
	return s.decisionRepo.FindByID(entityID, decisionID)
}

// ListDecisions retorna todas as decisões registradas pela entidade, da mais
// recente para a mais antiga. Não há query nova: apenas expõe o FindByEntity
// já existente na interface DecisionRepository.
func (s *DecisionService) ListDecisions(entityID string) ([]domain.Decision, error) {
	return s.decisionRepo.FindByEntity(entityID)
}

func (s *DecisionService) UpdateDecisionStatus(entityID string, decisionID int64, status domain.DecisionStatus) error {
	return s.decisionRepo.UpdateStatus(entityID, decisionID, status)
}

func generateHash(content string, entityID string) string {
	salted := fmt.Sprintf("%s:%s:DIGNA_SALT_v1", content, entityID)
	hash := sha256.Sum256([]byte(salted))
	return hex.EncodeToString(hash[:])
}
