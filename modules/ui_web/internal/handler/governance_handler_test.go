package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/providentia/digna/lifecycle/pkg/lifecycle"
)

func newTestGovernanceHandler(t *testing.T) (*GovernanceHandler, string) {
	t.Helper()

	// BaseHandler carrega templates com caminho relativo ("templates"), resolvido a
	// partir do cwd do processo — `go test` roda este pacote com cwd em
	// internal/handler. t.Chdir fixa o cwd esperado só durante o teste (padrão
	// ING-01, usado em cash_handler_test.go).
	t.Chdir("../..")

	lm := lifecycle.NewSQLiteManagerWithDataDir(t.TempDir())
	t.Cleanup(func() {
		_ = lm.CloseAll()
	})

	h, err := NewGovernanceHandler(lm)
	if err != nil {
		t.Fatalf("NewGovernanceHandler() error = %v", err)
	}
	return h, "entity-gov-" + t.Name()
}

func formPost(t *testing.T, handler http.HandlerFunc, target string, values url.Values) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

func TestGovernanceHandler_RegisterRoutes(t *testing.T) {
	mux := http.NewServeMux()
	h := &GovernanceHandler{}

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("RegisterRoutes() panicked: %v", r)
		}
	}()
	h.RegisterRoutes(mux)

	// Rotas registradas: uma requisição a rota inexistente dá 404 do mux;
	// nas registradas, o handler responde (mesmo que com 405/400 de validação).
	cases := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/governance", http.StatusBadRequest},           // sem entity_id
		{http.MethodPost, "/api/governance/decision", http.StatusBadRequest},
		{http.MethodPost, "/api/governance/decision/status", http.StatusBadRequest},
		{http.MethodGet, "/nao-existe", http.StatusNotFound},
	}

	mux2 := http.NewServeMux()
	h.RegisterRoutes(mux2)

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		w := httptest.NewRecorder()
		mux2.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}

func TestGovernancePage_RequiresEntityID(t *testing.T) {
	h, _ := newTestGovernanceHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/governance", nil)
	w := httptest.NewRecorder()
	h.handleGovernancePage(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGovernancePage_RendersList(t *testing.T) {
	h, entityID := newTestGovernanceHandler(t)

	// Sem decisões ainda
	req := httptest.NewRequest(http.MethodGet, "/governance?entity_id="+entityID, nil)
	w := httptest.NewRecorder()
	h.handleGovernancePage(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", w.Code)
	}
	body := w.Body.String()
	if strings.Contains(body, "Failed to render template") {
		t.Fatal("template rendering failed")
	}
	if !strings.Contains(body, "Registrar nova decisão") {
		t.Error("page should contain the register form")
	}
	if !strings.Contains(body, "Nenhuma decisão registrada ainda") {
		t.Error("empty state message missing")
	}

	// Registra uma decisão e recarrega a página
	values := url.Values{}
	values.Set("entity_id", entityID)
	values.Set("title", "Aprovação do orçamento")
	values.Set("content", "Ata aprovada em assembleia presencial")
	w = formPost(t, h.handleRegisterDecision, "/api/governance/decision", values)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("register: got %d, want 303 (redirect)", w.Code)
	}
	if !strings.Contains(w.Header().Get("Location"), "/governance?entity_id="+entityID) {
		t.Errorf("redirect Location = %q", w.Header().Get("Location"))
	}

	req = httptest.NewRequest(http.MethodGet, "/governance?entity_id="+entityID, nil)
	w = httptest.NewRecorder()
	h.handleGovernancePage(w, req)

	body = w.Body.String()
	if w.Code != http.StatusOK {
		t.Fatalf("page after register: got %d, want 200", w.Code)
	}
	if !strings.Contains(body, "Aprovação do orçamento") {
		t.Error("registered decision title missing from list")
	}
	if !strings.Contains(body, "Rascunho") {
		t.Error("status label Rascunho missing from list")
	}
	if !strings.Contains(body, "registrada em") {
		t.Error("list should show 'registrada em' (CreatedAt), não data de assembleia")
	}
	if strings.Contains(body, "data da assembleia") {
		t.Error("não deve implicar data real de assembleia (simplificação do contrato)")
	}
}

func TestGovernanceHandler_RegisterDecision_Validation(t *testing.T) {
	h, entityID := newTestGovernanceHandler(t)

	cases := []struct {
		name   string
		values url.Values
	}{
		{"missing entity", url.Values{"title": {"t"}, "content": {"c"}}},
		{"missing title", url.Values{"entity_id": {entityID}, "content": {"c"}}},
		{"blank title", url.Values{"entity_id": {entityID}, "title": {"   "}, "content": {"c"}}},
		{"missing content", url.Values{"entity_id": {entityID}, "title": {"t"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/governance/decision", strings.NewReader(tc.values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			h.handleRegisterDecision(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("got %d, want %d", w.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestGovernanceHandler_RegisterDecision_MethodNotAllowed(t *testing.T) {
	h, _ := newTestGovernanceHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/api/governance/decision", nil)
	w := httptest.NewRecorder()
	h.handleRegisterDecision(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("got %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestGovernanceHandler_UpdateStatus(t *testing.T) {
	h, entityID := newTestGovernanceHandler(t)

	values := url.Values{}
	values.Set("entity_id", entityID)
	values.Set("title", "Compra coletiva")
	values.Set("content", "ata da compra coletiva")
	req := httptest.NewRequest(http.MethodPost, "/api/governance/decision", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.handleRegisterDecision(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("register: got %d, want 303", w.Code)
	}

	// Descobre o id via listagem
	listReq := httptest.NewRequest(http.MethodGet, "/governance?entity_id="+entityID, nil)
	listW := httptest.NewRecorder()
	h.handleGovernancePage(listW, listReq)
	body := listW.Body.String()
	if !strings.Contains(body, "decision_id") {
		t.Fatal("list page should render status forms with decision_id")
	}

	statusValues := url.Values{}
	statusValues.Set("entity_id", entityID)
	statusValues.Set("decision_id", "1")
	statusValues.Set("status", "APPROVED")
	req = httptest.NewRequest(http.MethodPost, "/api/governance/decision/status", strings.NewReader(statusValues.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	h.handleUpdateDecisionStatus(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("update status: got %d, want 303", w.Code)
	}

	listReq = httptest.NewRequest(http.MethodGet, "/governance?entity_id="+entityID, nil)
	listW = httptest.NewRecorder()
	h.handleGovernancePage(listW, listReq)
	if !strings.Contains(listW.Body.String(), "Aprovada") {
		t.Error("status should appear as Aprovada after update")
	}
}

func TestGovernanceHandler_UpdateStatus_Validation(t *testing.T) {
	h, entityID := newTestGovernanceHandler(t)

	cases := []struct {
		name   string
		values url.Values
	}{
		{"invalid status", url.Values{"entity_id": {entityID}, "decision_id": {"1"}, "status": {"DRAFT"}}},
		{"unknown status", url.Values{"entity_id": {entityID}, "decision_id": {"1"}, "status": {"QUE ????"}}},
		{"missing entity", url.Values{"decision_id": {"1"}, "status": {"APPROVED"}}},
		{"bad decision id", url.Values{"entity_id": {entityID}, "decision_id": {"abc"}, "status": {"APPROVED"}}},
		{"zero decision id", url.Values{"entity_id": {entityID}, "decision_id": {"0"}, "status": {"APPROVED"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/governance/decision/status", strings.NewReader(tc.values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			h.handleUpdateDecisionStatus(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("got %d, want %d", w.Code, http.StatusBadRequest)
			}
		})
	}
}
