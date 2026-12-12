package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/providentia/digna/core_lume/pkg/governance"
)

// fakeAssemblyDecisionLookup implementa AssemblyDecisionLookup em memória,
// sem SQLite real — exercita o adaptador isoladamente. O isolamento entre
// entidades é simulado pela chave entityID do mapa (no Service real é o
// banco SQLite separado). Quando errNotFound é nil, decisões ausentes
// retornam (nil, nil) — usado para testar a defesa contra lookups que
// violam o contrato da interface.
type fakeAssemblyDecisionLookup struct {
	decisions   map[string]map[int64]*governance.DecisionRecord // entityID → id → record
	errNotFound error
}

func newFakeAssemblyDecisionLookup() *fakeAssemblyDecisionLookup {
	return &fakeAssemblyDecisionLookup{
		decisions:   make(map[string]map[int64]*governance.DecisionRecord),
		errNotFound: errors.New("decision not found"),
	}
}

func (f *fakeAssemblyDecisionLookup) GetDecisionByID(entityID string, id int64) (*governance.DecisionRecord, error) {
	record, ok := f.decisions[entityID][id]
	if !ok {
		if f.errNotFound != nil {
			return nil, f.errNotFound
		}
		return nil, nil
	}
	return record, nil
}

func TestGovernanceAssemblyRepository_FindByID(t *testing.T) {
	decisionDate := time.Now()

	lookup := newFakeAssemblyDecisionLookup()
	lookup.decisions["entity-ok"] = map[int64]*governance.DecisionRecord{
		7: {
			ID:           7,
			Title:        "Aprovação do rateio",
			ContentHash:  "abc123",
			Status:       governance.StatusApproved,
			DecisionDate: decisionDate, // hoje é sempre zero no Service real
		},
	}

	repo := NewGovernanceAssemblyRepository(lookup, "entity-ok")

	t.Run("mapeamento_do_registro", func(t *testing.T) {
		decision, err := repo.FindByID(context.Background(), 7)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		if decision.ID != 7 {
			t.Errorf("ID = %d, want 7", decision.ID)
		}
		// EntityID vem do entityID capturado na construção, não do record.
		if decision.EntityID != "entity-ok" {
			t.Errorf("EntityID = %q, want %q", decision.EntityID, "entity-ok")
		}
		if decision.Title != "Aprovação do rateio" {
			t.Errorf("Title = %q", decision.Title)
		}
		if decision.Status != "APPROVED" {
			t.Errorf("Status = %q, want APPROVED", decision.Status)
		}
		// Content é sempre "": governance.Service nunca persiste o texto
		// completo, só o hash (limitação documentada no contrato GOV-02).
		if decision.Content != "" {
			t.Errorf("Content = %q, want vazio (só o hash é persistido)", decision.Content)
		}
		// DecisionDate passa pelo record — sempre zero no Service real hoje
		// (limitação herdada, documentada no contrato GOV-02).
		if !decision.DecisionDate.Equal(decisionDate) {
			t.Errorf("DecisionDate = %v, want o valor vindo do record", decision.DecisionDate)
		}
	})

	t.Run("nao_encontrado", func(t *testing.T) {
		if _, err := repo.FindByID(context.Background(), 999); err == nil {
			t.Error("FindByID() com id inexistente deveria retornar erro")
		}
	})

	t.Run("entidade_errada", func(t *testing.T) {
		otherRepo := NewGovernanceAssemblyRepository(lookup, "entity-outra")
		if _, err := otherRepo.FindByID(context.Background(), 7); err == nil {
			t.Error("FindByID() com entidade errada deveria retornar erro (decisão de outra entidade)")
		}
	})
}

func TestGovernanceAssemblyRepository_NilRecord(t *testing.T) {
	// Lookup que viola o contrato da interface (retorna nil, nil) não pode
	// causar nil pointer dereference no consumidor.
	lookup := newFakeAssemblyDecisionLookup()
	lookup.errNotFound = nil
	repo := NewGovernanceAssemblyRepository(lookup, "entity-ok")

	decision, err := repo.FindByID(context.Background(), 999)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if decision != nil {
		t.Errorf("FindByID() = %v, want nil para record nil", decision)
	}
}

// Garante que *governance.Service satisfaz AssemblyDecisionLookup por
// tipagem implícita (se a assinatura de GetDecisionByID mudar, o build quebra
// aqui).
var _ AssemblyDecisionLookup = (*governance.Service)(nil)
