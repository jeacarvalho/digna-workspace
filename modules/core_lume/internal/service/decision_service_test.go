package service

import (
	"errors"
	"testing"

	"github.com/providentia/digna/core_lume/internal/domain"
)

// fakeDecisionRepository implementa repository.DecisionRepository em memória,
// apenas para exercitar DecisionService sem banco (o contrato não altera o
// repositório SQLite; testá-lo não é objetivo aqui).
type fakeDecisionRepository struct {
	decisions []*domain.Decision
	nextID    int64
}

func (f *fakeDecisionRepository) Save(decision *domain.Decision) (int64, error) {
	f.nextID++
	decision.ID = f.nextID
	f.decisions = append(f.decisions, decision)
	return decision.ID, nil
}

func (f *fakeDecisionRepository) FindByHash(entityID, hash string) (*domain.Decision, error) {
	for _, d := range f.decisions {
		if d.EntityID == entityID && d.ContentHash == hash {
			return d, nil
		}
	}
	return nil, ErrDecisionNotFoundForTest
}

func (f *fakeDecisionRepository) FindByID(entityID string, decisionID int64) (*domain.Decision, error) {
	for _, d := range f.decisions {
		if d.EntityID == entityID && d.ID == decisionID {
			return d, nil
		}
	}
	return nil, ErrDecisionNotFoundForTest
}

func (f *fakeDecisionRepository) UpdateStatus(entityID string, decisionID int64, status domain.DecisionStatus) error {
	for _, d := range f.decisions {
		if d.EntityID == entityID && d.ID == decisionID {
			d.Status = status
			return nil
		}
	}
	return ErrDecisionNotFoundForTest
}

func (f *fakeDecisionRepository) FindByEntity(entityID string) ([]domain.Decision, error) {
	var result []domain.Decision
	for _, d := range f.decisions {
		if d.EntityID == entityID {
			result = append(result, *d)
		}
	}
	return result, nil
}

// Sentinela local para o fake (não conflita com erros de produção).
var ErrDecisionNotFoundForTest = errors.New("decision not found")

func TestDecisionService_RecordDecision_Success(t *testing.T) {
	repo := &fakeDecisionRepository{}
	svc := NewDecisionService(repo)

	entityID := "entity-1"
	hash, err := svc.RecordDecision(entityID, "Aprovação do orçamento", "Texto da ata aprovada em assembleia")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	if hash == "" {
		t.Fatal("RecordDecision() returned empty hash")
	}
	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64 (sha256 hex)", len(hash))
	}
	if hash != generateHash("Texto da ata aprovada em assembleia", entityID) {
		t.Error("hash does not match generateHash(content, entityID)")
	}

	if len(repo.decisions) != 1 {
		t.Fatalf("saved %d decisions, want 1", len(repo.decisions))
	}
	saved := repo.decisions[0]
	if saved.Title != "Aprovação do orçamento" {
		t.Errorf("Title = %q", saved.Title)
	}
	if saved.Status != domain.StatusDraft {
		t.Errorf("Status = %q, want DRAFT", saved.Status)
	}
	if saved.Content == "" {
		t.Error("Content should be kept on the domain object")
	}
}

func TestDecisionService_RecordDecision_Validation(t *testing.T) {
	repo := &fakeDecisionRepository{}
	svc := NewDecisionService(repo)

	if _, err := svc.RecordDecision("entity-1", "", "content"); err != ErrTitleEmpty {
		t.Errorf("empty title: got %v, want ErrTitleEmpty", err)
	}
	if _, err := svc.RecordDecision("entity-1", "title", ""); err != ErrContentEmpty {
		t.Errorf("empty content: got %v, want ErrContentEmpty", err)
	}
	if len(repo.decisions) != 0 {
		t.Errorf("nothing should be saved on validation error, got %d", len(repo.decisions))
	}
}

func TestDecisionService_ListDecisions(t *testing.T) {
	repo := &fakeDecisionRepository{}
	svc := NewDecisionService(repo)

	_, err := svc.RecordDecision("entity-1", "Primeira decisão", "ata 1")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}
	_, err = svc.RecordDecision("entity-2", "Outra entidade", "ata 2")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}
	_, err = svc.RecordDecision("entity-1", "Segunda decisão", "ata 3")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	list, err := svc.ListDecisions("entity-1")
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("len(ListDecisions(entity-1)) = %d, want 2 (só da própria entidade)", len(list))
	}
	for _, d := range list {
		if d.EntityID != "entity-1" {
			t.Errorf("decision from wrong entity: %q", d.EntityID)
		}
	}
}

func TestDecisionService_GetDecisionByID(t *testing.T) {
	repo := &fakeDecisionRepository{}
	svc := NewDecisionService(repo)

	entityID := "entity-1"
	if _, err := svc.RecordDecision(entityID, "Decisão por ID", "ata da decisão"); err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	t.Run("encontrado", func(t *testing.T) {
		found, err := svc.GetDecisionByID(entityID, 1)
		if err != nil {
			t.Fatalf("GetDecisionByID() error = %v", err)
		}
		if found.ID != 1 {
			t.Errorf("ID = %d, want 1", found.ID)
		}
		if found.Title != "Decisão por ID" {
			t.Errorf("Title = %q", found.Title)
		}
	})

	t.Run("id_inexistente", func(t *testing.T) {
		if _, err := svc.GetDecisionByID(entityID, 999); err == nil {
			t.Error("GetDecisionByID() com id inexistente deveria retornar erro")
		}
	})

	t.Run("entidade_errada", func(t *testing.T) {
		if _, err := svc.GetDecisionByID("entity-2", 1); err == nil {
			t.Error("GetDecisionByID() com entidade errada deveria retornar erro")
		}
	})
}

func TestDecisionService_UpdateDecisionStatus(t *testing.T) {
	repo := &fakeDecisionRepository{}
	svc := NewDecisionService(repo)

	if _, err := svc.RecordDecision("entity-1", "Decisão", "ata"); err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	err := svc.UpdateDecisionStatus("entity-1", 1, domain.StatusApproved)
	if err != nil {
		t.Fatalf("UpdateDecisionStatus() error = %v", err)
	}
	if repo.decisions[0].Status != domain.StatusApproved {
		t.Errorf("Status = %q, want APPROVED", repo.decisions[0].Status)
	}

	if err := svc.UpdateDecisionStatus("entity-1", 999, domain.StatusApproved); err == nil {
		t.Error("UpdateDecisionStatus() on nonexistent id should return an error")
	}
}

func TestGenerateHash_DeterministicAndDistinct(t *testing.T) {
	h1 := generateHash("mesmo conteúdo", "entidade-a")
	h2 := generateHash("mesmo conteúdo", "entidade-a")
	if h1 != h2 {
		t.Error("same content + entity must produce the same hash")
	}

	h3 := generateHash("outro conteúdo", "entidade-a")
	if h1 == h3 {
		t.Error("different content must produce a different hash")
	}

	h4 := generateHash("mesmo conteúdo", "entidade-b")
	if h1 == h4 {
		t.Error("different entity must produce a different hash (salt por entidade)")
	}
}
