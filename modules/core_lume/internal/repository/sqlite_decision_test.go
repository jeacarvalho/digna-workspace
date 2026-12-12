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

func TestSQLiteDecisionRepository_FindByID(t *testing.T) {
	repo, cleanup := setupTestDecisionRepo(t)
	defer cleanup()

	entityID := generateTestID("entity")

	decision := &domain.Decision{
		EntityID:    entityID,
		Title:       "Aprovação da compra coletiva",
		ContentHash: generateTestID("hash"),
		Status:      domain.StatusDraft,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	id, err := repo.Save(decision)
	if err != nil {
		t.Fatalf("failed to save decision: %v", err)
	}

	t.Run("encontrado", func(t *testing.T) {
		found, err := repo.FindByID(entityID, id)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		if found.ID != id {
			t.Errorf("ID = %d, want %d", found.ID, id)
		}
		if found.Title != decision.Title {
			t.Errorf("Title = %q, want %q", found.Title, decision.Title)
		}
		if found.ContentHash != decision.ContentHash {
			t.Errorf("ContentHash = %q, want %q", found.ContentHash, decision.ContentHash)
		}
		if found.Status != domain.StatusDraft {
			t.Errorf("Status = %q, want DRAFT", found.Status)
		}
	})

	t.Run("nao_encontrado", func(t *testing.T) {
		if _, err := repo.FindByID(entityID, id+999); err == nil {
			t.Error("FindByID() com id inexistente deveria retornar erro")
		}
	})

	t.Run("entidade_errada", func(t *testing.T) {
		// O isolamento entre entidades é o banco SQLite separado: uma entidade
		// diferente não enxerga a decisão da outra, mesmo com o mesmo ID.
		otherEntityID := generateTestID("entity")
		if _, err := repo.FindByID(otherEntityID, id); err == nil {
			t.Error("FindByID() com entidade errada deveria retornar erro (decisão não existe no banco dela)")
		}
	})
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
