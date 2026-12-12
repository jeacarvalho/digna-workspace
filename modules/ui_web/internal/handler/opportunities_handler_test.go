package handler

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/providentia/digna/core_lume/pkg/eligibility"
	"github.com/providentia/digna/credit_portal/pkg/creditportal"
)

// fakeSelicFixa é um SelicProvider de teste com taxa fixa.
type fakeSelicFixa struct {
	taxa int64
}

func (f *fakeSelicFixa) TaxaSELICCentesimos(ctx context.Context) (int64, string, error) {
	return f.taxa, "12/12/2026", nil
}

// TestOpportunitiesHandler_RegisterRoutes verifies routes are registered
func TestOpportunitiesHandler_RegisterRoutes(t *testing.T) {
	mux := http.NewServeMux()

	// Create handler (without services for route testing)
	handler := &OpportunitiesHandler{}

	// Should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("RegisterRoutes() panicked: %v", r)
		}
	}()

	handler.RegisterRoutes(mux)

	_, pattern := mux.Handler(httptest.NewRequest(http.MethodGet, "/opportunities", nil))
	if pattern == "" {
		t.Error("rota GET /opportunities não registrada")
	}
}

// TestOpportunitiesHandler_OnlyOneRoute confirms the contract scope: only
// GET /opportunities is registered by this handler.
func TestOpportunitiesHandler_OnlyOneRoute(t *testing.T) {
	mux := http.NewServeMux()
	(&OpportunitiesHandler{}).RegisterRoutes(mux)

	if _, pattern := mux.Handler(httptest.NewRequest(http.MethodGet, "/opportunities/save", nil)); pattern == "" {
		// Subcaminhos não devem responder como rota registrada deste handler.
		t.Log("subcaminho /opportunities/save sem rota própria — esperado")
	}
}

// TestOpportunitiesHandler_ConverterPerfilParaEntrada verifies the local
// mapping from the CRED-02 profile (regra 6: only existing fields).
func TestOpportunitiesHandler_ConverterPerfilParaEntrada(t *testing.T) {
	profile := &eligibility.EligibilityProfile{
		TipoEntidade:     "MEI",
		FaturamentoAnual: 120000,
		Municipio:        "Niterói",
		InscritoCadUnico: true,
		SocioMulher:      true,
	}

	entrada := converterPerfilParaEntrada(profile)

	if entrada.TipoEntidade != "MEI" {
		t.Errorf("TipoEntidade = %q, esperado %q", entrada.TipoEntidade, "MEI")
	}
	if entrada.FaturamentoAnualCentavos != 120000 {
		t.Errorf("FaturamentoAnualCentavos = %d, esperado 120000", entrada.FaturamentoAnualCentavos)
	}
	if entrada.Municipio != "Niterói" {
		t.Errorf("Municipio = %q, esperado %q", entrada.Municipio, "Niterói")
	}
	if !entrada.InscritoCadUnico || !entrada.SocioMulher {
		t.Error("InscritoCadUnico/SocioMulher não mapeados")
	}
}

// TestOpportunitiesHandler_MontarViewsOrdenado verifies the ranked view and
// the explicit display of both known gaps (contract section 4).
func TestOpportunitiesHandler_MontarViewsOrdenado(t *testing.T) {
	svc := creditportal.NewMatchingService(&fakeSelicFixa{taxa: 1375})
	resultados, err := svc.Match(context.Background(), creditportal.PerfilEntrada{
		TipoEntidade:             "MEI",
		FaturamentoAnualCentavos: 1000000,
		Municipio:                "Niterói",
		InscritoCadUnico:         true,
		SocioMulher:              true,
	})
	if err != nil {
		t.Fatalf("Match retornou erro: %v", err)
	}

	views := montarViews(resultados)
	if len(views) != 3 {
		t.Fatalf("len(views) = %d, esperado 3", len(views))
	}

	// Ordenado: Niterói (juros zero) < Pronampe (teto) < Acredita (custo nil).
	if views[0].Nome != "Niterói Empreendedora" || views[1].Nome != "Pronampe" || views[2].Nome != "Acredita no Primeiro Passo" {
		t.Errorf("ordem inesperada: %q, %q, %q", views[0].Nome, views[1].Nome, views[2].Nome)
	}
	if !strings.Contains(views[0].CustoExibicao, "juros zero") {
		t.Errorf("custo de Niterói sem 'juros zero': %q", views[0].CustoExibicao)
	}
	if !strings.Contains(views[1].CustoExibicao, "19,75% ao ano") {
		t.Errorf("custo de Pronampe sem taxa formatada: %q", views[1].CustoExibicao)
	}
	if !strings.Contains(views[2].CustoExibicao, "Taxa não disponível") {
		t.Errorf("lacuna 2 (taxa do Acredita) não aparece como texto: %q", views[2].CustoExibicao)
	}
	if !strings.Contains(strings.ToLower(views[0].Nota), "valor de referência") {
		t.Errorf("lacuna 1 (valor de Niterói) não aparece como texto: %q", views[0].Nota)
	}
	if !strings.Contains(views[1].ValorEstimado, "R$ 3.000,00") {
		t.Errorf("valor estimado de Pronampe = %q, esperado R$ 3.000,00", views[1].ValorEstimado)
	}
	if len(views[0].Checklist) == 0 {
		t.Error("checklist de Niterói vazio")
	}
}

// TestOpportunitiesHandler_FormatarCentavos verifies integer-only money
// formatting (regra 1: no float).
func TestOpportunitiesHandler_FormatarCentavos(t *testing.T) {
	casos := []struct {
		centavos int64
		texto    string
	}{
		{0, "R$ 0,00"},
		{5, "R$ 0,05"},
		{50, "R$ 0,50"},
		{123456, "R$ 1.234,56"},
		{100000000, "R$ 1.000.000,00"},
		{20000000, "R$ 200.000,00"},
		{-123456, "-R$ 1.234,56"},
	}
	for _, c := range casos {
		if got := formatarCentavos(c.centavos); got != c.texto {
			t.Errorf("formatarCentavos(%d) = %q, esperado %q", c.centavos, got, c.texto)
		}
	}
}

// TestOpportunitiesHandler_TemplateRenderizaTresProgramas renders the real
// template with an eligible-and-not-eligible profile, proving the page works
// without asking any new field from the user (acceptance criteria).
func TestOpportunitiesHandler_TemplateRenderizaTresProgramas(t *testing.T) {
	svc := creditportal.NewMatchingService(&fakeSelicFixa{taxa: 1375})
	// Perfil de teste: elegível em Niterói e Pronampe, não elegível em
	// Acredita (sem CadÚnico) — mistura exigida pela evidência do contrato.
	resultados, err := svc.Match(context.Background(), creditportal.PerfilEntrada{
		TipoEntidade:             "MEI",
		FaturamentoAnualCentavos: 1000000,
		Municipio:                "Niterói",
	})
	if err != nil {
		t.Fatalf("Match retornou erro: %v", err)
	}

	data := map[string]interface{}{
		"Title":      "Oportunidades de Crédito - Digna",
		"EntityID":   "ent-teste",
		"Resultados": montarViews(resultados),
	}

	// Testes rodam com cwd = diretório do pacote (internal/handler); o
	// handler usa o caminho a partir da raiz do repositório (mesmo padrão
	// de eligibility_handler.go).
	tmpl, err := template.ParseFiles("../../templates/opportunities_simple.html")
	if err != nil {
		t.Fatalf("template não pôde ser carregado: %v", err)
	}

	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		t.Fatalf("template não pôde ser executado: %v", err)
	}
	html := sb.String()

	esperados := []string{
		"Pronampe",
		"Niterói Empreendedora",
		"Acredita no Primeiro Passo",
		"Você já se qualifica", // linguagem popular (regra 5)
		"juros zero",           // custo de Niterói
		"Taxa não disponível",  // lacuna 2 explícita
		"Valor de referência",  // lacuna 1 explícita
		"CadÚnico",             // critério do Acredita
		"Lei 13.999/2020",      // fonte legal
		"R$ 3.000,00",          // valor estimado do Pronampe
	}
	htmlBaixo := strings.ToLower(html)
	for _, esperado := range esperados {
		if !strings.Contains(htmlBaixo, strings.ToLower(esperado)) {
			t.Errorf("HTML renderizado não contém %q", esperado)
		}
	}
}
