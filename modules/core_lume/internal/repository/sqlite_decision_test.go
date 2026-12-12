package repository

import (
	"testing"
	"time"

	"github.com/providentia/digna/core_lume/internal/domain"
	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

func setupTestDecisionRepo(t *testing.T) (*SQLiteDecisionRepository, func()) {
	lm := lifecycle.NewSQLiteManager()
	repo := NewSQLiteDecisionRepository(lm)

	cleanup := func() {
		_ = lm.CloseAll()
	}

	return repo, cleanup
}

func findByContentHash(t *testing.T, list []domain.Decision, hash string) *domain.Decision {
	t.Helper()
	for i := range list {
		if list[i].ContentHash == hash {
			return &list[i]
		}
	}
	return nil
}

func TestSQLiteDecisionRepository_SaveAndFindByEntity(t *testing.T) {
	repo, cleanup := setupTestDecisionRepo(t)
	defer cleanup()

	entityID := generateTestID("entity")
	createdAt := time.Now()

	decision := &domain.Decision{
		EntityID:    entityID,
		Title:       "Aprovação do orçamento anual",
		ContentHash: generateTestID("hash"),
		Status:      domain.StatusDraft,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}

	id, err := repo.Save(decision)
	if err != nil {
		t.Fatalf("failed to save decision: %v", err)
	}

	list, err := repo.FindByEntity(entityID)
	if err != nil {
		t.Fatalf("failed to list decisions: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(list))
	}

	found := findByContentHash(t, list, decision.ContentHash)
	if found == nil {
		t.Fatalf("saved decision not found in listing")
	}

	if found.ID != id {
		t.Errorf("expected ID %d, got %d", id, found.ID)
	}
	if found.Title != decision.Title {
		t.Errorf("expected Title %q, got %q", decision.Title, found.Title)
	}
	if found.Status != domain.StatusDraft {
		t.Errorf("expected status DRAFT, got %s", found.Status)
	}
	if found.DecisionDate != nil {
		t.Errorf("expected nil DecisionDate, got %v", found.DecisionDate)
	}
	// created_at é gravado como INTEGER unix por Save e precisa voltar como
	// time.Time no FindByEntity (bug de scan corrigido pelo GOV-01).
	if found.CreatedAt.Unix() != createdAt.Unix() {
		t.Errorf("expected CreatedAt %v, got %v", createdAt, found.CreatedAt)
	}
}

func TestSQLiteDecisionRepository_FindByEntity_KeepsDecisionDate(t *testing.T) {
	repo, cleanup := setupTestDecisionRepo(t)
	defer cleanup()

	entityID := generateTestID("entity")
	decisionDate := time.Now()

	decision := &domain.Decision{
		EntityID:     entityID,
		Title:        "Aprovação do relatório de atividades",
		ContentHash:  generateTestID("hash"),
		Status:       domain.StatusApproved,
		DecisionDate: &decisionDate,
		CreatedAt:    decisionDate,
		UpdatedAt:    decisionDate,
	}

	if _, err := repo.Save(decision); err != nil {
		t.Fatalf("failed to save decision: %v", err)
	}

	list, err := repo.FindByEntity(entityID)
	if err != nil {
		t.Fatalf("failed to list decisions: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(list))
	}

	found := findByContentHash(t, list, decision.ContentHash)
	if found == nil {
		t.Fatalf("saved decision not found in listing")
	}
	if found.DecisionDate == nil || found.DecisionDate.Unix() != decisionDate.Unix() {
		t.Errorf("expected DecisionDate %v, got %v", decisionDate, found.DecisionDate)
	}
}
