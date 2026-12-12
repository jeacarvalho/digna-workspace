package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/providentia/digna/core_lume/pkg/eligibility"
	"github.com/providentia/digna/credit_portal/pkg/creditportal"
	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

// OpportunitiesHandler trata a página do Portal de Oportunidades (RF-20,
// CRED-05): match automático do perfil de elegibilidade (CRED-02) contra os
// 3 programas prioritários do MVP, sem pedir nenhum campo novo (regra 6).
type OpportunitiesHandler struct {
	*BaseHandler
	eligibilityService *eligibility.Service
	matchingService    *creditportal.MatchingService
}

// NewOpportunitiesHandler creates a new OpportunitiesHandler
func NewOpportunitiesHandler(lm lifecycle.LifecycleManager, matchingService *creditportal.MatchingService) (*OpportunitiesHandler, error) {
	base := NewBaseHandler(lm, true)

	return &OpportunitiesHandler{
		BaseHandler:        base,
		eligibilityService: eligibility.NewService(lm),
		matchingService:    matchingService,
	}, nil
}

// RegisterRoutes registers the handler routes
func (h *OpportunitiesHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/opportunities", h.handleOpportunitiesPage)
}

// programaView é a visão pronta para exibição de um ResultadoMatch: todos
// os números já traduzidos para texto em reais/porcentagem com aritmética
// inteira (regra 1) — o template não faz conta.
type programaView struct {
	Nome             string
	Descricao        string
	FonteLegal       string
	Elegivel         bool
	PrioridadeMulher bool
	Atendidos        []string
	NaoAtendidos     []string
	ValorTexto       string
	ValorEstimado    string
	CustoExibicao    string
	Nota             string
	Checklist        []itemChecklistView
}

// itemChecklistView é o item do checklist pronto para exibição.
type itemChecklistView struct {
	Documento string
	Presente  bool
}

// handleOpportunitiesPage displays the opportunities page
func (h *OpportunitiesHandler) handleOpportunitiesPage(w http.ResponseWriter, r *http.Request) {
	entityID := getEntityID(r)
	if entityID == "" {
		http.Error(w, "Entidade não identificada", http.StatusBadRequest)
		return
	}

	// Initialize table if needed
	if err := h.eligibilityService.EnsureTableExists(entityID); err != nil {
		http.Error(w, fmt.Sprintf("Erro ao inicializar tabela: %v", err), http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	// Regra 6: perfil 100% reaproveitado de CRED-02, nenhum campo novo.
	profile, err := h.eligibilityService.GetOrCreateProfile(ctx, entityID, "")
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro ao carregar perfil: %v", err), http.StatusInternalServerError)
		return
	}

	resultados, err := h.matchingService.Match(ctx, converterPerfilParaEntrada(profile))
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro ao avaliar oportunidades: %v", err), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":      "Oportunidades de Crédito - Digna",
		"EntityID":   entityID,
		"Resultados": montarViews(resultados),
	}

	tmplPath := "modules/ui_web/templates/opportunities_simple.html"
	tmpl, err := template.New("opportunities_simple.html").ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro ao carregar página: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
	}
}

// converterPerfilParaEntrada traduz o perfil de CRED-02 (core_lume) para os
// tipos próprios do credit_portal. A tradução entre módulos fica aqui, na
// camada de integração do ui_web — nunca dentro de credit_portal
// (CRED-05, seção 1).
func converterPerfilParaEntrada(profile *eligibility.EligibilityProfile) creditportal.PerfilEntrada {
	return creditportal.PerfilEntrada{
		TipoEntidade:             profile.TipoEntidade,
		FaturamentoAnualCentavos: profile.FaturamentoAnual,
		Municipio:                profile.Municipio,
		InscritoCadUnico:         profile.InscritoCadUnico,
		SocioMulher:              profile.SocioMulher,
	}
}

// montarViews converte os resultados do match em visões prontas para o
// template. As duas lacunas do contrato (seção 4) aparecem aqui como texto
// explícito: nota de valor de referência (Niterói) e "taxa não disponível"
// (Acredita) — nunca silenciosas.
func montarViews(resultados []creditportal.ResultadoMatch) []programaView {
	views := make([]programaView, 0, len(resultados))
	for _, r := range resultados {
		v := programaView{
			Nome:             r.Programa,
			Descricao:        r.Descricao,
			FonteLegal:       r.FonteLegal,
			Elegivel:         r.Elegivel,
			PrioridadeMulher: r.PrioridadeMulher,
			Atendidos:        r.CriteriosAtendidos,
			NaoAtendidos:     r.CriteriosNaoAtendidos,
			ValorTexto:       r.ValorTexto,
			Nota:             r.Nota,
			CustoExibicao:    custoExibicao(r),
		}
		if r.ValorEstimadoCentavos != nil {
			v.ValorEstimado = "Para o seu faturamento, isso dá aproximadamente " +
				formatarCentavos(*r.ValorEstimadoCentavos) + "."
		}
		for _, item := range r.Checklist {
			v.Checklist = append(v.Checklist, itemChecklistView{Documento: item.Documento, Presente: item.Presente})
		}
		views = append(views, v)
	}
	return views
}

// custoExibicao traduz o custo para texto popular: "taxa não disponível"
// quando não calculável (lacuna 2), texto do catálogo quando disponível.
func custoExibicao(r creditportal.ResultadoMatch) string {
	if r.CustoEfetivoCentesimos == nil {
		return "Taxa não disponível — ainda não temos uma fonte confiável para informar a taxa deste programa. Isso não muda se você é elegível ou não."
	}
	if r.CustoTexto != "" {
		return r.CustoTexto
	}
	return formatarTaxaAoAno(*r.CustoEfetivoCentesimos)
}

// formatarTaxaAoAno traduz centésimos de ponto percentual em texto legível:
// 1975 -> "19,75% ao ano". Só aritmética inteira (regra 1).
func formatarTaxaAoAno(centesimos int64) string {
	return fmt.Sprintf("%d,%02d%% ao ano", centesimos/100, centesimos%100)
}

// formatarCentavos traduz um valor em centavos (regra 1 Anti-Float) em
// texto em reais com separador de milhar: 123456 -> "R$ 1.234,56".
// Só aritmética inteira.
func formatarCentavos(centavos int64) string {
	if centavos < 0 {
		return "-" + formatarCentavos(-centavos)
	}
	reais := centavos / 100
	resto := centavos % 100

	var grupos []int64
	for reais > 0 {
		grupos = append(grupos, reais%1000)
		reais /= 1000
	}

	inteiro := "0"
	if len(grupos) > 0 {
		partes := make([]string, len(grupos))
		for i, grupo := range grupos {
			if i == len(grupos)-1 {
				partes[i] = strconv.FormatInt(grupo, 10)
			} else {
				partes[i] = fmt.Sprintf("%03d", grupo)
			}
		}
		for i, j := 0, len(partes)-1; i < j; i, j = i+1, j-1 {
			partes[i], partes[j] = partes[j], partes[i]
		}
		inteiro = strings.Join(partes, ".")
	}

	return fmt.Sprintf("R$ %s,%02d", inteiro, resto)
}
