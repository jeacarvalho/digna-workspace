package creditportal

import (
	"context"
	"errors"
	"testing"
)

// fakeSelic é um SelicProvider de teste que registra quantas vezes foi
// chamado (lição de CRED-04: cobrir o wiring público, não só o domínio).
type fakeSelic struct {
	taxa     int64
	erro     error
	chamadas int
}

func (f *fakeSelic) TaxaSELICCentesimos(ctx context.Context) (int64, string, error) {
	f.chamadas++
	if f.erro != nil {
		return 0, "", f.erro
	}
	return f.taxa, "12/12/2026", nil
}

// perfilAptoPronampe atende o único programa que usa a SELIC.
var perfilAptoPronampe = PerfilEntrada{
	TipoEntidade:             "MEI",
	FaturamentoAnualCentavos: 1000000,
	Municipio:                "Niterói",
	InscritoCadUnico:         true,
}

// TestNewMatchingService cobre o construtor.
func TestNewMatchingService(t *testing.T) {
	fake := &fakeSelic{taxa: 1375}
	svc := NewMatchingService(fake)
	if svc == nil {
		t.Fatal("NewMatchingService devolveu nil")
	}
	if svc.selic != SelicProvider(fake) {
		t.Error("construtor não guardou o SelicProvider informado")
	}
	if NewMatchingService(nil) == nil {
		t.Error("NewMatchingService(nil) deveria devolver serviço funcional")
	}
}

// TestMatchSucesso cobre o caminho feliz: 3 programas, ranqueados, com o
// custo do Pronampe = SELIC + 600 e a SELIC consultada exatamente uma vez.
func TestMatchSucesso(t *testing.T) {
	fake := &fakeSelic{taxa: 1375}
	svc := NewMatchingService(fake)

	resultados, err := svc.Match(context.Background(), perfilAptoPronampe)
	if err != nil {
		t.Fatalf("Match retornou erro inesperado: %v", err)
	}
	if len(resultados) != 3 {
		t.Fatalf("len(resultados) = %d, esperado 3", len(resultados))
	}
	if fake.chamadas != 1 {
		t.Errorf("SELIC consultada %d vezes, esperado 1", fake.chamadas)
	}

	// Ranqueado: Niterói (juros zero) < Pronampe (teto) < Acredita (sem custo).
	esperados := []string{"Niterói Empreendedora", "Pronampe", "Acredita no Primeiro Passo"}
	for i, esperado := range esperados {
		if resultados[i].Programa != esperado {
			t.Errorf("resultados[%d].Programa = %q, esperado %q", i, resultados[i].Programa, esperado)
		}
	}
	if !resultados[0].Elegivel || !resultados[1].Elegivel || !resultados[2].Elegivel {
		t.Error("perfil de teste deveria ser elegível aos 3 programas")
	}
	if resultados[1].CustoEfetivoCentesimos == nil || *resultados[1].CustoEfetivoCentesimos != 1975 {
		t.Errorf("custo do Pronampe = %v, esperado 1975", resultados[1].CustoEfetivoCentesimos)
	}
}

// TestMatchFalhaSelicNaoDerrubaResultado cobre a regra central: falha
// externa degrada só o custo — Pronampe sai elegível sem custo calculável.
func TestMatchFalhaSelicNaoDerrubaResultado(t *testing.T) {
	fake := &fakeSelic{erro: errors.New("BCB indisponível")}
	svc := NewMatchingService(fake)

	resultados, err := svc.Match(context.Background(), perfilAptoPronampe)
	if err != nil {
		t.Fatalf("falha do SelicProvider não deve virar erro do Match: %v", err)
	}
	if len(resultados) != 3 {
		t.Fatalf("len(resultados) = %d, esperado 3", len(resultados))
	}
	var pronampe *ResultadoMatch
	for i := range resultados {
		if resultados[i].Programa == "Pronampe" {
			pronampe = &resultados[i]
		}
	}
	if pronampe == nil {
		t.Fatal("Pronampe ausente do resultado")
	}
	if !pronampe.Elegivel {
		t.Error("Pronampe deveria continuar elegível com SELIC indisponível")
	}
	if pronampe.CustoEfetivoCentesimos != nil {
		t.Errorf("custo do Pronampe = %v, esperado nil com SELIC indisponível", pronampe.CustoEfetivoCentesimos)
	}
}

// TestMatchNaoConsultaSelicSemPrecisa cobre a economia de chamada externa:
// perfil que não atende o Pronampe não consulta a SELIC.
func TestMatchNaoConsultaSelicSemPrecisa(t *testing.T) {
	fake := &fakeSelic{taxa: 1375}
	svc := NewMatchingService(fake)

	_, err := svc.Match(context.Background(), PerfilEntrada{TipoEntidade: "Cooperativa"})
	if err != nil {
		t.Fatalf("Match retornou erro inesperado: %v", err)
	}
	if fake.chamadas != 0 {
		t.Errorf("SELIC consultada %d vezes, esperado 0", fake.chamadas)
	}
}

// TestMatchSemSelicProvider cobre o serviço montado sem fonte de SELIC.
func TestMatchSemSelicProvider(t *testing.T) {
	svc := NewMatchingService(nil)

	resultados, err := svc.Match(context.Background(), perfilAptoPronampe)
	if err != nil {
		t.Fatalf("Match retornou erro inesperado: %v", err)
	}
	if len(resultados) != 3 {
		t.Fatalf("len(resultados) = %d, esperado 3", len(resultados))
	}
	for _, r := range resultados {
		if r.Programa == "Pronampe" && r.CustoEfetivoCentesimos != nil {
			t.Errorf("custo do Pronampe = %v, esperado nil sem SelicProvider", r.CustoEfetivoCentesimos)
		}
	}
}
