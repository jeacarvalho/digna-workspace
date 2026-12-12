package domain

import (
	"strings"
	"testing"
)

func TestParseTaxaSELIC(t *testing.T) {
	testes := []struct {
		nome     string
		valor    string
		esperado int64
		temErro  bool
	}{
		// Formato confirmado do BCB: string decimal com ponto e até 2 casas.
		{"2 casas decimais", "13.75", 1375, false},
		{"1 casa decimal", "14.5", 1450, false},
		{"0 casas decimais", "14", 1400, false},
		{"zero com casa decimal", "0.0", 0, false},
		{"zero puro", "0", 0, false},
		{"menor que um por cento", "0.75", 75, false},
		{"zeros à esquerda", "00.50", 50, false},

		// Formatos inesperados: erro explícito, nunca truncar ou inventar.
		{"string vazia", "", 0, true},
		{"3 casas decimais (BLOQUEIO previsto)", "13.755", 0, true},
		{"vírgula em vez de ponto", "13,75", 0, true},
		{"ponto sem decimais", "13.", 0, true},
		{"ponto sem parte inteira", ".75", 0, true},
		{"só ponto", ".", 0, true},
		{"não é número", "abc", 0, true},
		{"sinal negativo", "-13.75", 0, true},
		{"espaço no início", " 13.75", 0, true},
		{"espaço no fim", "13.75 ", 0, true},
		{"letra misturada", "1a.5", 0, true},
		{"overflow de int64", "99999999999999999999.99", 0, true},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			taxa, err := ParseTaxaSELIC(tt.valor)

			if tt.temErro {
				if err == nil {
					t.Fatalf("ParseTaxaSELIC(%q) deveria retornar erro, retornou %d", tt.valor, taxa)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTaxaSELIC(%q) erro inesperado: %v", tt.valor, err)
			}
			if taxa != tt.esperado {
				t.Fatalf("ParseTaxaSELIC(%q) = %d, esperado %d", tt.valor, taxa, tt.esperado)
			}
		})
	}
}

func TestFormatarTaxa(t *testing.T) {
	testes := []struct {
		centesimos int64
		esperado   string
	}{
		{1375, "13,75"},
		{1450, "14,50"},
		{1400, "14,00"},
		{0, "0,00"},
		{75, "0,75"},
	}

	for _, tt := range testes {
		if got := FormatarTaxa(tt.centesimos); got != tt.esperado {
			t.Errorf("FormatarTaxa(%d) = %q, esperado %q", tt.centesimos, got, tt.esperado)
		}
	}
}

func TestInterpretar(t *testing.T) {
	ind := Indicator{
		TaxaCentesimos: 1375,
		DataReferencia: "27/01/2027",
		ColetadoEm:     1765411200,
		Fonte:          FonteBCBSGS,
	}

	texto := Interpretar(ind)

	if !strings.HasPrefix(texto, "Hoje, para comparar, o governo cobra 13,75% ao ano") {
		t.Errorf("frase não começa com a linguagem popular esperada: %q", texto)
	}
	if !strings.Contains(texto, "27/01/2027") {
		t.Errorf("frase deveria citar a data de referência do dado: %q", texto)
	}
	if strings.ContainsAny(texto, "{}") {
		t.Errorf("frase não deveria expor formato técnico de dado: %q", texto)
	}
	if outro := Interpretar(ind); outro != texto {
		t.Errorf("Interpretar não é determinística: %q != %q", texto, outro)
	}
}
