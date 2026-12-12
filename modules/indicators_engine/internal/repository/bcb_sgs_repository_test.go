package repository

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/providentia/digna/indicators_engine/internal/domain"
)

// fakeLogger registra as chamadas de log para verificação.
type fakeLogger struct {
	registros []string
	err       error
}

func (f *fakeLogger) RegistrarChamadaBCB(_ context.Context, status string, detalhe string) error {
	f.registros = append(f.registros, status+"|"+detalhe)
	return f.err
}

const respostaBCBPadrao = `[{"data":"27/01/2027","valor":"13.75"}]`

func TestBCBSGSRepository_BuscarTaxaSELIC_Sucesso(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/dados/serie/bcdata.sgs.432/dados/ultimos/1") {
			t.Errorf("caminho inesperado: %s", r.URL.Path)
		}
		if r.URL.Query().Get("formato") != "json" {
			t.Errorf("esperado formato=json, got %q", r.URL.Query().Get("formato"))
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(respostaBCBPadrao))
	}))
	defer servidor.Close()

	logger := &fakeLogger{}
	repo := NewBCBSGSRepository(servidor.URL, 0, logger)

	ind, err := repo.BuscarTaxaSELIC(context.Background())
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if ind.TaxaCentesimos != 1375 {
		t.Errorf("TaxaCentesimos = %d, esperado 1375", ind.TaxaCentesimos)
	}
	if ind.DataReferencia != "27/01/2027" {
		t.Errorf("DataReferencia = %q, esperado 27/01/2027", ind.DataReferencia)
	}
	if ind.Fonte != domain.FonteBCBSGS {
		t.Errorf("Fonte = %q, esperado %q", ind.Fonte, domain.FonteBCBSGS)
	}
	if ind.ColetadoEm <= 0 {
		t.Errorf("ColetadoEm deveria ser o instante local da coleta, got %d", ind.ColetadoEm)
	}

	if len(logger.registros) != 1 {
		t.Fatalf("esperado 1 registro de log, got %d", len(logger.registros))
	}
	if !strings.HasPrefix(logger.registros[0], "SUCCESS|") {
		t.Errorf("log deveria registrar SUCCESS, got %q", logger.registros[0])
	}
}

func TestBCBSGSRepository_BuscarTaxaSELIC_Falhas(t *testing.T) {
	testes := []struct {
		nome      string
		resposta  string
		status    int
		fragmento string
	}{
		{"status 500", respostaBCBPadrao, http.StatusInternalServerError, "status 500"},
		{"corpo não é JSON", "<html>erro</html>", http.StatusOK, "decodificando resposta"},
		{"série vazia", "[]", http.StatusOK, "0 amostras, esperado 1"},
		{"mais de uma amostra", `[{"data":"26/01/2027","valor":"13.75"},{"data":"27/01/2027","valor":"13.75"}]`, http.StatusOK, "2 amostras, esperado 1"},
		{"campo valor ausente", `[{"data":"27/01/2027"}]`, http.StatusOK, "string vazia"},
		{"formato de valor com 3 casas (BLOQUEIO)", `[{"data":"27/01/2027","valor":"13.755"}]`, http.StatusOK, "formato inesperado"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.resposta))
			}))
			defer servidor.Close()

			logger := &fakeLogger{}
			repo := NewBCBSGSRepository(servidor.URL, 0, logger)

			ind, err := repo.BuscarTaxaSELIC(context.Background())
			if err == nil {
				t.Fatalf("deveria retornar erro, retornou %+v", ind)
			}
			if !strings.Contains(err.Error(), tt.fragmento) {
				t.Errorf("erro %q deveria conter %q", err.Error(), tt.fragmento)
			}
			if len(logger.registros) != 1 || !strings.HasPrefix(logger.registros[0], "ERROR|") {
				t.Errorf("log deveria registrar ERROR, got %v", logger.registros)
			}
		})
	}
}

func TestBCBSGSRepository_BuscarTaxaSELIC_FalhaDeRede(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := servidor.URL
	servidor.Close() // nenhum servidor ouvindo: falha de rede real

	logger := &fakeLogger{}
	repo := NewBCBSGSRepository(url, time.Second, logger)

	if _, err := repo.BuscarTaxaSELIC(context.Background()); err == nil {
		t.Fatal("deveria retornar erro de rede")
	}
	if len(logger.registros) != 1 || !strings.HasPrefix(logger.registros[0], "ERROR|") {
		t.Errorf("log deveria registrar ERROR, got %v", logger.registros)
	}
}

func TestBCBSGSRepository_FalhaDeLogNaoESilenciada(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(respostaBCBPadrao))
	}))
	defer servidor.Close()

	logger := &fakeLogger{err: errors.New("disco cheio")}
	repo := NewBCBSGSRepository(servidor.URL, 0, logger)

	ind, err := repo.BuscarTaxaSELIC(context.Background())
	if err == nil {
		t.Fatal("falha ao gravar o log deveria aparecer no erro, não ser silenciada")
	}
	if !strings.Contains(err.Error(), "registrando log da chamada BCB") {
		t.Errorf("erro deveria mencionar a falha de log, got %q", err.Error())
	}
	if ind.TaxaCentesimos != 1375 {
		t.Errorf("o valor em si deveria ter sido coletado, got %d", ind.TaxaCentesimos)
	}
}

func TestBCBSGSRepository_PadroesDeConstrutor(t *testing.T) {
	repo := NewBCBSGSRepository("", 0, nil)
	if repo.baseURL != baseURLPadraoBCB {
		t.Errorf("baseURL padrão = %q, esperado %q", repo.baseURL, baseURLPadraoBCB)
	}
	if repo.client.Timeout != timeoutPadraoBCB {
		t.Errorf("timeout padrão = %v, esperado %v", repo.client.Timeout, timeoutPadraoBCB)
	}
	if repo.logger != nil {
		t.Error("logger deveria ser opcional (nil)")
	}
}
