package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/providentia/digna/core_lume/pkg/governance"
	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

// GovernanceHandler expõe o registro e a consulta de decisões de assembleia.
// O sistema registra o resultado de uma assembleia que já aconteceu fora dele —
// não substitui o espaço de diálogo presencial (não há votação online aqui).
type GovernanceHandler struct {
	*BaseHandler
	lifecycleManager  lifecycle.LifecycleManager
	governanceService *governance.Service
}

// NewGovernanceHandler cria um novo GovernanceHandler
func NewGovernanceHandler(lm lifecycle.LifecycleManager) (*GovernanceHandler, error) {
	base := NewBaseHandler(lm, true)

	return &GovernanceHandler{
		BaseHandler:       base,
		lifecycleManager:  lm,
		governanceService: governance.NewService(lm),
	}, nil
}

// RegisterRoutes registers the handler routes
func (h *GovernanceHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/governance", h.handleGovernancePage)
	mux.HandleFunc("/api/governance/decision", h.handleRegisterDecision)
	mux.HandleFunc("/api/governance/decision/status", h.handleUpdateDecisionStatus)
}

// DecisionView é a representação de uma decisão para a tela, com rótulos em
// linguagem do domínio solidário (regra 5 — pedagogia social).
type DecisionView struct {
	ID          int64
	Title       string
	VerifyCode  string
	Status      string
	StatusLabel string
	StatusClass string
	CreatedAt   string
}

// handleGovernancePage displays the assembly decisions page (register + list)
func (h *GovernanceHandler) handleGovernancePage(w http.ResponseWriter, r *http.Request) {
	entityID := r.URL.Query().Get("entity_id")
	if entityID == "" {
		http.Error(w, "entity_id é obrigatório", http.StatusBadRequest)
		return
	}

	data := map[string]interface{}{
		"Title":     "Decisões de Assembleia - Digna",
		"EntityID":  entityID,
		"Decisions": h.listDecisionViews(entityID),
	}

	h.RenderTemplate(w, "governance_simple.html", data)
}

// listDecisionViews converte os registros do serviço para a view da tela,
// com rótulos e classes de status calculados no handler (template enxuto).
func (h *GovernanceHandler) listDecisionViews(entityID string) []DecisionView {
	records, err := h.governanceService.ListDecisions(entityID)
	if err != nil {
		slog.Error("GovernanceHandler - Failed to list decisions", "error", err, "entity_id", entityID)
		return []DecisionView{}
	}

	views := make([]DecisionView, 0, len(records))
	for _, record := range records {
		views = append(views, DecisionView{
			ID:          record.ID,
			Title:       record.Title,
			VerifyCode:  record.ContentHash,
			Status:      string(record.Status),
			StatusLabel: decisionStatusLabel(string(record.Status)),
			StatusClass: decisionStatusClass(string(record.Status)),
			CreatedAt:   record.CreatedAt.Format("02/01/2006 15:04"),
		})
	}

	return views
}

// handleRegisterDecision registra a ata de uma decisão tomada em assembleia
func (h *GovernanceHandler) handleRegisterDecision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entityID := r.FormValue("entity_id")
	if entityID == "" {
		http.Error(w, "entity_id é obrigatório", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))

	if title == "" {
		http.Error(w, "Título da decisão é obrigatório", http.StatusBadRequest)
		return
	}
	if content == "" {
		http.Error(w, "Conteúdo da ata é obrigatório", http.StatusBadRequest)
		return
	}

	if _, err := h.governanceService.RecordDecision(entityID, title, content); err != nil {
		http.Error(w, fmt.Sprintf("Erro ao registrar decisão: %v", err), http.StatusInternalServerError)
		return
	}

	// Padrão POST-Redirect-GET: volta para a própria página, que lista a decisão nova
	http.Redirect(w, r, "/governance?entity_id="+entityID, http.StatusSeeOther)
}

// handleUpdateDecisionStatus marca o resultado de uma decisão já registrada
// (aprovada/rejeitada/arquivada), refletindo o que foi decidido na assembleia
func (h *GovernanceHandler) handleUpdateDecisionStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entityID := r.FormValue("entity_id")
	if entityID == "" {
		http.Error(w, "entity_id é obrigatório", http.StatusBadRequest)
		return
	}

	decisionID, err := strconv.ParseInt(r.FormValue("decision_id"), 10, 64)
	if err != nil || decisionID <= 0 {
		http.Error(w, "Identificador da decisão inválido", http.StatusBadRequest)
		return
	}

	status := governance.DecisionStatus(r.FormValue("status"))
	switch status {
	case governance.StatusApproved, governance.StatusRejected, governance.StatusArchived:
		// status válido para a tela
	default:
		http.Error(w, "Status inválido", http.StatusBadRequest)
		return
	}

	if err := h.governanceService.UpdateDecisionStatus(entityID, decisionID, status); err != nil {
		http.Error(w, fmt.Sprintf("Erro ao atualizar status da decisão: %v", err), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/governance?entity_id="+entityID, http.StatusSeeOther)
}

// decisionStatusLabel traduz o status interno para linguagem do coletivo
func decisionStatusLabel(status string) string {
	switch status {
	case string(governance.StatusDraft):
		return "Rascunho"
	case string(governance.StatusApproved):
		return "Aprovada"
	case string(governance.StatusRejected):
		return "Rejeitada"
	case string(governance.StatusArchived):
		return "Arquivada"
	default:
		return status
	}
}

// decisionStatusClass devolve as classes Tailwind do selo de status
func decisionStatusClass(status string) string {
	switch status {
	case string(governance.StatusApproved):
		return "bg-green-100 text-green-800 border-green-300"
	case string(governance.StatusRejected):
		return "bg-red-100 text-red-800 border-red-300"
	case string(governance.StatusArchived):
		return "bg-gray-100 text-gray-800 border-gray-300"
	default: // DRAFT e desconhecidos
		return "bg-yellow-100 text-yellow-800 border-yellow-300"
	}
}
