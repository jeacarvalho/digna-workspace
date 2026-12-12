package repository

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/providentia/digna/indicators_engine/internal/domain"
)

func novoCacheTeste(t *testing.T) *SQLiteCacheRepository {
	t.Helper()
	repo, err := NewSQLiteCacheRepository(filepath.Join(t.TempDir(), "indicators_engine.db"))
	if err != nil {
		t.Fatalf("erro criando cache de teste: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return repo
}

func TestSQLiteCacheRepository_ObterSemCacheNenhum(t *testing.T) {
	repo := novoCacheTeste(t)

	ind, err := repo.Obter(context.Background())
	if err != nil {
		t.Fatalf("cache vazio deveria ser nil sem erro, got erro %v", err)
	}
	if ind != nil {
		t.Errorf("cache vazio deveria devolver nil, got %+v", ind)
	}
}

func TestSQLiteCacheRepository_SalvarEObter(t *testing.T) {
	repo := novoCacheTeste(t)
	ctx := context.Background()

	esperado := domain.Indicator{
		TaxaCentesimos: 1375,
		DataReferencia: "27/01/2027",
		ColetadoEm:     1765411200,
		Fonte:          domain.FonteBCBSGS,
	}
	if err := repo.Salvar(ctx, esperado); err != nil {
		t.Fatalf("erro salvando: %v", err)
	}

	ind, err := repo.Obter(ctx)
	if err != nil {
		t.Fatalf("erro obtendo: %v", err)
	}
	if ind == nil {
		t.Fatal("cache não deveria estar vazio após Salvar")
	}
	if ind.TaxaCentesimos != esperado.TaxaCentesimos ||
		ind.DataReferencia != esperado.DataReferencia ||
		ind.ColetadoEm != esperado.ColetadoEm ||
		ind.Fonte != esperado.Fonte {
		t.Errorf("roundtrip divergiu: got %+v, esperado %+v", ind, esperado)
	}
}

func TestSQLiteCacheRepository_SalvarSubstituiAnterior(t *testing.T) {
	repo := novoCacheTeste(t)
	ctx := context.Background()

	antigo := domain.Indicator{TaxaCentesimos: 1375, DataReferencia: "27/01/2027", ColetadoEm: 1765411200, Fonte: domain.FonteBCBSGS}
	novo := domain.Indicator{TaxaCentesimos: 1400, DataReferencia: "18/03/2027", ColetadoEm: 1770595200, Fonte: domain.FonteBCBSGS}

	if err := repo.Salvar(ctx, antigo); err != nil {
		t.Fatalf("erro salvando valor antigo: %v", err)
	}
	if err := repo.Salvar(ctx, novo); err != nil {
		t.Fatalf("erro salvando valor novo: %v", err)
	}

	ind, err := repo.Obter(ctx)
	if err != nil {
		t.Fatalf("erro obtendo: %v", err)
	}
	if ind.TaxaCentesimos != novo.TaxaCentesimos || ind.DataReferencia != novo.DataReferencia {
		t.Errorf("cache deveria guardar só o valor mais recente: got %+v", ind)
	}
}

func TestSQLiteCacheRepository_RegistrarChamadaBCB(t *testing.T) {
	repo := novoCacheTeste(t)

	if err := repo.RegistrarChamadaBCB(context.Background(), "ERROR", "BCB SGS retornou status 500"); err != nil {
		t.Fatalf("erro registrando log: %v", err)
	}

	var total int
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM bcb_call_logs WHERE status = 'ERROR'").Scan(&total); err != nil {
		t.Fatalf("erro contando logs: %v", err)
	}
	if total != 1 {
		t.Errorf("esperado 1 linha de log de chamada externa, got %d", total)
	}
}

func TestSQLiteCacheRepository_CaminhoInvalido(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "nao", "existe", "cache.db")

	if _, err := NewSQLiteCacheRepository(caminho); err == nil {
		t.Fatal("diretório inexistente deveria falhar explicitamente")
	}
}
