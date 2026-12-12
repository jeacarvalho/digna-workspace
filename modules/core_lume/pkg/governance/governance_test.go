package governance

import (
	"fmt"
	"testing"
	"time"

	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

func newTestService(t *testing.T) (*Service, string) {
	t.Helper()

	lm := lifecycle.NewSQLiteManagerWithDataDir(t.TempDir())
	t.Cleanup(func() {
		_ = lm.CloseAll()
	})

	entityID := fmt.Sprintf("entity-gov-%d", time.Now().UnixNano())
	return NewService(lm), entityID
}

func TestService_RecordAndGetDecision(t *testing.T) {
	svc, entityID := newTestService(t)

	hash, err := svc.RecordDecision(entityID, "Aprovação do orçamento", "Ata aprovada por unanimidade")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}
	if len(hash) != 64 {
		t.Errorf("hash length = %d, want 64", len(hash))
	}

	record, err := svc.GetDecisionByHash(entityID, hash)
	if err != nil {
		t.Fatalf("GetDecisionByHash() error = %v", err)
	}
	if record.Title != "Aprovação do orçamento" {
		t.Errorf("Title = %q", record.Title)
	}
	if record.Status != StatusDraft {
		t.Errorf("Status = %q, want DRAFT", record.Status)
	}
}

func TestService_GetDecisionByID(t *testing.T) {
	svc, entityID := newTestService(t)

	hash, err := svc.RecordDecision(entityID, "Aprovação do rateio", "Ata do rateio de sobras")
	if err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	// Recupera o ID pela listagem (o hash não é a chave numérica).
	records, err := svc.ListDecisions(entityID)
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len(ListDecisions()) = %d, want 1", len(records))
	}
	id := records[0].ID

	t.Run("encontrado", func(t *testing.T) {
		record, err := svc.GetDecisionByID(entityID, id)
		if err != nil {
			t.Fatalf("GetDecisionByID() error = %v", err)
		}
		if record.ID != id {
			t.Errorf("ID = %d, want %d", record.ID, id)
		}
		if record.Title != "Aprovação do rateio" {
			t.Errorf("Title = %q", record.Title)
		}
		if record.ContentHash != hash {
			t.Errorf("ContentHash = %q, want %q", record.ContentHash, hash)
		}
		if record.Status != StatusDraft {
			t.Errorf("Status = %q, want DRAFT", record.Status)
		}
		// Espelha GetDecisionByHash: DecisionDate zerado porque a data real da
		// assembleia não é capturada hoje (limitação documentada no contrato).
		if !record.DecisionDate.IsZero() {
			t.Error("DecisionDate should be zero (data real da assembleia não é capturada)")
		}
	})

	t.Run("id_inexistente", func(t *testing.T) {
		if _, err := svc.GetDecisionByID(entityID, id+999); err == nil {
			t.Error("GetDecisionByID() com id inexistente deveria retornar erro")
		}
	})

	t.Run("entidade_errada", func(t *testing.T) {
		otherEntityID := entityID + "-outra"
		if _, err := svc.GetDecisionByID(otherEntityID, id); err == nil {
			t.Error("GetDecisionByID() com entidade errada deveria retornar erro")
		}
	})
}

func TestService_RecordDecision_Validation(t *testing.T) {
	svc, entityID := newTestService(t)

	if _, err := svc.RecordDecision(entityID, "", "conteúdo"); err == nil {
		t.Error("empty title should return an error")
	}
	if _, err := svc.RecordDecision(entityID, "título", ""); err == nil {
		t.Error("empty content should return an error")
	}
}

func TestService_ListDecisions_Empty(t *testing.T) {
	svc, entityID := newTestService(t)

	records, err := svc.ListDecisions(entityID)
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(records) != 0 {
		t.Errorf("len(ListDecisions()) = %d, want 0", len(records))
	}
}

func TestService_ListDecisions_ReturnsRegisteredDecisions(t *testing.T) {
	svc, entityID := newTestService(t)

	if _, err := svc.RecordDecision(entityID, "Primeira decisão", "ata 1"); err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}
	if _, err := svc.RecordDecision(entityID, "Segunda decisão", "ata 2"); err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	records, err := svc.ListDecisions(entityID)
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("len(ListDecisions()) = %d, want 2", len(records))
	}

	for _, record := range records {
		if record.Status != StatusDraft {
			t.Errorf("Status = %q, want DRAFT", record.Status)
		}
		if record.CreatedAt.IsZero() {
			t.Error("CreatedAt should carry the registration moment")
		}
		if record.DecisionDate.IsZero() {
			// conforme o contrato: DecisionDate fica zerado porque a data real
			// da assembleia não é capturada — a tela usa CreatedAt
		} else {
			t.Error("DecisionDate should be zero (data real da assembleia não é capturada)")
		}
	}

	// Isolamento por entidade (regra 2): outra entidade não vê as decisões
	otherRecords, err := svc.ListDecisions(entityID + "-outra")
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(otherRecords) != 0 {
		t.Errorf("len(ListDecisions(other)) = %d, want 0", len(otherRecords))
	}
}

func TestService_ListAndChangeStatus(t *testing.T) {
	svc, entityID := newTestService(t)

	if _, err := svc.RecordDecision(entityID, "Compra coletiva", "ata da compra coletiva"); err != nil {
		t.Fatalf("RecordDecision() error = %v", err)
	}

	records, err := svc.ListDecisions(entityID)
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len(ListDecisions()) = %d, want 1", len(records))
	}

	if err := svc.UpdateDecisionStatus(entityID, records[0].ID, StatusApproved); err != nil {
		t.Fatalf("UpdateDecisionStatus() error = %v", err)
	}

	records, err = svc.ListDecisions(entityID)
	if err != nil {
		t.Fatalf("ListDecisions() error = %v", err)
	}
	if records[0].Status != StatusApproved {
		t.Errorf("Status = %q, want APPROVED", records[0].Status)
	}
}
