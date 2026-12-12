package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/providentia/digna/indicators_engine/internal/domain"
	_ "github.com/mattn/go-sqlite3"
)

// SQLiteCacheRepository implementa domain.IndicatorCache sobre um arquivo
// SQLite dedicado deste módulo (regra 2: aberto direto via sql.Open, fora do
// LifecycleManager, pois SELIC é dado público de mercado sem relação
// inter-tenant). No mesmo arquivo fica a tabela própria de log das chamadas
// externas ao BCB (padrão de modules/integrations/internal/repository/mock.go:
// tabela própria de log, nunca silenciar falha).
type SQLiteCacheRepository struct {
	db *sql.DB
}

// NewSQLiteCacheRepository abre (ou cria) o arquivo de cache e garante as
// tabelas. O DSN segue o padrão de escrita de
// modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go:
// sem mode=ro, com journal WAL e foreign keys.
func NewSQLiteCacheRepository(dbPath string) (*SQLiteCacheRepository, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("caminho do arquivo de cache é obrigatório")
	}

	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_foreign_keys=ON", dbPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrindo cache de indicadores: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectando ao cache de indicadores em %s: %w", dbPath, err)
	}

	r := &SQLiteCacheRepository{db: db}
	if err := r.criarTabelas(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return r, nil
}

func (r *SQLiteCacheRepository) criarTabelas() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS indicator_cache (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			taxa_centesimos INTEGER NOT NULL,
			data_referencia TEXT NOT NULL,
			coletado_em INTEGER NOT NULL,
			fonte TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS bcb_call_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			status TEXT NOT NULL,
			detalhe TEXT,
			timestamp INTEGER DEFAULT (strftime('%s', 'now'))
		);
	`)
	if err != nil {
		return fmt.Errorf("criando tabelas do cache de indicadores: %w", err)
	}
	return nil
}

// Obter devolve o último indicador em cache, ou nil (sem erro) quando não
// há valor nenhum.
func (r *SQLiteCacheRepository) Obter(ctx context.Context) (*domain.Indicator, error) {
	var ind domain.Indicator
	err := r.db.QueryRowContext(ctx,
		"SELECT taxa_centesimos, data_referencia, coletado_em, fonte FROM indicator_cache WHERE id = 1",
	).Scan(&ind.TaxaCentesimos, &ind.DataReferencia, &ind.ColetadoEm, &ind.Fonte)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo cache de indicadores: %w", err)
	}
	return &ind, nil
}

// Salvar grava o indicador como única linha do cache (série de um valor só:
// o novo substitui o anterior).
func (r *SQLiteCacheRepository) Salvar(ctx context.Context, ind domain.Indicator) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT OR REPLACE INTO indicator_cache (id, taxa_centesimos, data_referencia, coletado_em, fonte) VALUES (1, ?, ?, ?, ?)",
		ind.TaxaCentesimos, ind.DataReferencia, ind.ColetadoEm, ind.Fonte,
	)
	if err != nil {
		return fmt.Errorf("salvando cache de indicadores: %w", err)
	}
	return nil
}

// RegistrarChamadaBCB grava uma linha no log de chamadas externas.
func (r *SQLiteCacheRepository) RegistrarChamadaBCB(ctx context.Context, status string, detalhe string) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO bcb_call_logs (status, detalhe) VALUES (?, ?)",
		status, detalhe,
	)
	if err != nil {
		return fmt.Errorf("registrando log da chamada BCB: %w", err)
	}
	return nil
}

// Close fecha a conexão com o arquivo de cache.
func (r *SQLiteCacheRepository) Close() error {
	return r.db.Close()
}
