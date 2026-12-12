package domain

import (
	"testing"
)

// TestAvaliarPronampeElegivelComTaxa cobre o caso feliz: MEI com SELIC
// informada, custo teto = SELIC + 600 e valor estimado = 30% do faturamento
// em inteiro (regra 1).
func TestAvaliarPronampeElegivelComTaxa(t *testing.T) {
	taxa := int64(1375)
	perfil := PerfilEntrada{
		TipoEntidade:             "MEI",
		FaturamentoAnualCentavos: 1000000, // R$ 10.000,00
		Municipio:                "Niterói",
		SocioMulher:              true,
	}
	r := avaliarPronampe(perfil, &taxa)

	if !r.Elegivel {
		t.Errorf("Elegivel = false, esperado true para MEI")
	}
	if r.CustoEfetivoCentesimos == nil || *r.CustoEfetivoCentesimos != 1975 {
		t.Errorf("CustoEfetivoCentesimos = %v, esperado 1975 (13,75%% SELIC + 6 p.p.)", r.CustoEfetivoCentesimos)
	}
	if r.ValorEstimadoCentavos == nil || *r.ValorEstimadoCentavos != 300000 {
		t.Errorf("ValorEstimadoCentavos = %v, esperado 300000 (30%% de 1000000)", r.ValorEstimadoCentavos)
	}
	if !r.PrioridadeMulher {
		t.Errorf("PrioridadeMulher = false, esperado true")
	}
	if len(r.CriteriosAtendidos) != 1 || len(r.CriteriosNaoAtendidos) != 0 {
		t.Errorf("critérios inconsistentes: atendidos=%v nãoAtendidos=%v", r.CriteriosAtendidos, r.CriteriosNaoAtendidos)
	}
	if r.CustoTexto == "" {
		t.Errorf("CustoTexto vazio com taxa informada")
	}
}

// TestAvaliarPronampeSemTaxa cobre a degradação: SELIC indisponível ->
// custo nil (elegível sem custo calculável), nunca bloqueia o resultado.
func TestAvaliarPronampeSemTaxa(t *testing.T) {
	r := avaliarPronampe(PerfilEntrada{TipoEntidade: "EPP"}, nil)
	if !r.Elegivel {
		t.Errorf("Elegivel = false, esperado true para EPP")
	}
	if r.CustoEfetivoCentesimos != nil {
		t.Errorf("CustoEfetivoCentesimos = %v, esperado nil sem taxa", r.CustoEfetivoCentesimos)
	}
	if r.CustoTexto != "" {
		t.Errorf("CustoTexto = %q, esperado vazio sem taxa", r.CustoTexto)
	}
}

// TestAvaliarPronampeNaoElegivel cobre tipos fora do {MEI, ME, EPP} e a
// ausência de valor estimado para não elegíveis.
func TestAvaliarPronampeNaoElegivel(t *testing.T) {
	for _, tipo := range []string{"Cooperativa", "OSC", "PF", ""} {
		r := avaliarPronampe(PerfilEntrada{TipoEntidade: tipo, FaturamentoAnualCentavos: 500000}, nil)
		if r.Elegivel {
			t.Errorf("Elegivel = true para tipo %q, esperado false", tipo)
		}
		if r.ValorEstimadoCentavos != nil {
			t.Errorf("ValorEstimadoCentavos não nil para não elegível (tipo %q)", tipo)
		}
		if len(r.CriteriosNaoAtendidos) == 0 {
			t.Errorf("critério não atendido vazio para tipo %q", tipo)
		}
	}
}

// TestPrecisaTaxaSelic cobre a condição de chamada da fonte externa.
func TestPrecisaTaxaSelic(t *testing.T) {
	casos := []struct {
		tipo string
		quer bool
	}{
		{"MEI", true},
		{"ME", true},
		{"EPP", true},
		{"Cooperativa", false},
		{"OSC", false},
		{"", false},
	}
	for _, c := range casos {
		if got := PrecisaTaxaSelic(PerfilEntrada{TipoEntidade: c.tipo}); got != c.quer {
			t.Errorf("PrecisaTaxaSelic(%q) = %v, esperado %v", c.tipo, got, c.quer)
		}
	}
}

// TestAvaliarNiteroiEmpreendedora cobre a comparação do município com e sem
// acento, com e sem caixa, e o custo de juros zero.
func TestAvaliarNiteroiEmpreendedora(t *testing.T) {
	casos := []struct {
		municipio string
		elegivel  bool
	}{
		{"Niterói", true},
		{"niteroi", true},
		{"NITERÓI", true},
		{"  Niterói  ", true},
		{"niterói", true},
		{"São Gonçalo", false},
		{"Rio de Janeiro", false},
		{"", false},
	}
	for _, c := range casos {
		r := avaliarNiteroiEmpreendedora(PerfilEntrada{Municipio: c.municipio})
		if r.Elegivel != c.elegivel {
			t.Errorf("Elegivel = %v para município %q, esperado %v", r.Elegivel, c.municipio, c.elegivel)
		}
	}
	r := avaliarNiteroiEmpreendedora(PerfilEntrada{Municipio: "Niterói"})
	if r.CustoEfetivoCentesimos == nil || *r.CustoEfetivoCentesimos != 0 {
		t.Errorf("CustoEfetivoCentesimos = %v, esperado 0 (juros zero)", r.CustoEfetivoCentesimos)
	}
	if r.CustoTexto == "" {
		t.Errorf("CustoTexto vazio para juros zero")
	}
	if r.Nota == "" {
		t.Errorf("Nota vazia — lacuna 1 (valor de referência) precisa aparecer na UI")
	}
	if r.ValorTexto != "Até R$ 200 mil" {
		t.Errorf("ValorTexto = %q, esperado texto fixo do RF-20", r.ValorTexto)
	}
	semMunicipio := avaliarNiteroiEmpreendedora(PerfilEntrada{Municipio: ""})
	if len(semMunicipio.CriteriosNaoAtendidos) == 0 {
		t.Errorf("critério não atendido vazio quando município ausente")
	}
}

// TestAvaliarAcreditaPrimeiroPasso cobre a regra do CadÚnico e a lacuna 2:
// custo sempre nil, taxa nunca inventada.
func TestAvaliarAcreditaPrimeiroPasso(t *testing.T) {
	r := avaliarAcreditaPrimeiroPasso(PerfilEntrada{InscritoCadUnico: true})
	if !r.Elegivel {
		t.Errorf("Elegivel = false, esperado true com CadÚnico")
	}
	if r.CustoEfetivoCentesimos != nil {
		t.Errorf("CustoEfetivoCentesimos = %v, esperado nil (lacuna 2)", r.CustoEfetivoCentesimos)
	}
	if r.ValorTexto != "Cerca de R$ 6 mil (valor fixo do programa)" {
		t.Errorf("ValorTexto = %q, esperado texto fixo do RF-20", r.ValorTexto)
	}
	sem := avaliarAcreditaPrimeiroPasso(PerfilEntrada{})
	if sem.Elegivel {
		t.Errorf("Elegivel = true sem CadÚnico, esperado false")
	}
	if len(sem.CriteriosNaoAtendidos) == 0 {
		t.Errorf("critério não atendido vazio sem CadÚnico")
	}
}

// TestAvaliarTodos cobre a ordem fixa do catálogo e a propagação do
// PrioridadeMulher.
func TestAvaliarTodos(t *testing.T) {
	taxa := int64(1375)
	perfil := PerfilEntrada{
		TipoEntidade:             "ME",
		FaturamentoAnualCentavos: 100000,
		Municipio:                "Niterói",
		InscritoCadUnico:         true,
		SocioMulher:              true,
	}
	resultados := AvaliarTodos(perfil, &taxa)
	if len(resultados) != 3 {
		t.Fatalf("len(resultados) = %d, esperado 3", len(resultados))
	}
	nomes := []string{resultados[0].Programa, resultados[1].Programa, resultados[2].Programa}
	esperados := []string{programaPronampe, programaNiteroi, programaAcredita}
	for i, esperado := range esperados {
		if nomes[i] != esperado {
			t.Errorf("resultados[%d].Programa = %q, esperado %q", i, nomes[i], esperado)
		}
	}
	for i, r := range resultados {
		if !r.PrioridadeMulher {
			t.Errorf("resultados[%d].PrioridadeMulher = false, esperado true", i)
		}
		if len(r.Checklist) == 0 {
			t.Errorf("resultados[%d].Checklist vazio", i)
		}
	}
}

// TestRanquear cobre o ranqueamento completo: elegível com custo crescente
// < elegível sem custo < não elegível.
func TestRanquear(t *testing.T) {
	taxa := int64(1375)
	// Catálogo em ordem fixa: Pronampe (1975), Niterói (0), Acredita (nil),
	// mais um não elegível (Pronampe para Cooperativa).
	naoElegivel := avaliarPronampe(PerfilEntrada{TipoEntidade: "Cooperativa"}, nil)
	resultados := append(AvaliarTodos(PerfilEntrada{
		TipoEntidade:             "MEI",
		FaturamentoAnualCentavos: 1000000,
		Municipio:                "Niterói",
		InscritoCadUnico:         true,
	}, &taxa), naoElegivel)

	ordenado := Ranquear(resultados)
	if len(ordenado) != 4 {
		t.Fatalf("len(ordenado) = %d, esperado 4", len(ordenado))
	}
	nomes := []string{
		ordenado[0].Programa,
		ordenado[1].Programa,
		ordenado[2].Programa,
		ordenado[3].Programa,
	}
	esperados := []string{
		programaNiteroi,  // custo 0, o menor
		programaPronampe, // custo 1975
		programaAcredita, // elegível sem custo calculável
		programaPronampe, // não elegível por último
	}
	for i, esperado := range esperados {
		if nomes[i] != esperado {
			t.Errorf("ordenado[%d].Programa = %q, esperado %q", i, nomes[i], esperado)
		}
	}
	if ordenado[0].Elegivel == false || ordenado[1].Elegivel == false || ordenado[2].Elegivel == false {
		t.Errorf("três primeiros deveriam ser elegíveis")
	}
	if ordenado[3].Elegivel {
		t.Errorf("último deveria ser não elegível")
	}
}

// TestRanquearVazio cobre o caso sem resultados.
func TestRanquearVazio(t *testing.T) {
	ordenado := Ranquear(nil)
	if len(ordenado) != 0 {
		t.Errorf("len(ordenado) = %d, esperado 0", len(ordenado))
	}
}

// TestRanquearEmpatePreservaOrdem cobre a estabilidade dentro do grupo.
func TestRanquearEmpatePreservaOrdem(t *testing.T) {
	a := avaliarNiteroiEmpreendedora(PerfilEntrada{Municipio: "Niterói"})
	b := avaliarNiteroiEmpreendedora(PerfilEntrada{Municipio: "Niterói", SocioMulher: true})
	ordenado := Ranquear([]ResultadoMatch{b, a})
	if !ordenado[0].PrioridadeMulher || ordenado[1].PrioridadeMulher {
		t.Errorf("empate de custo não preservou a ordem original")
	}
}
