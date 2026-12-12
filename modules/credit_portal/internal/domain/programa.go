// Package domain contém o catálogo fixo dos 3 programas prioritários do MVP
// do Portal de Oportunidades (CRED-05, RF-20): Pronampe, Niterói
// Empreendedora e Acredita no Primeiro Passo. É cálculo puro sobre o perfil
// já preenchido em CRED-02 — sem banco próprio (regra 2), sem rede e sem
// import de nenhum outro módulo Digna (isolamento mais estrito decidido na
// ideação de CRED-05, seção 1 do contrato).
//
// Valores e regras de elegibilidade são os vigentes nas fontes legais
// citadas, na data do contrato (12/12/2026). Mudança de lei/decreto não é
// detectada automaticamente: o catálogo é código, não dado dinâmico. As
// duas lacunas conhecidas (valor de Niterói Empreendedora; taxa do Acredita
// no Primeiro Passo) estão registradas no contrato, seção 4, e aparecem na
// interface como texto explícito — nunca um número inventado.
package domain

import (
	"fmt"
	"sort"
	"strings"
)

// Nomes fixos do catálogo (ordem de exibição definida por Ranquear).
const (
	programaPronampe = "Pronampe"
	programaNiteroi  = "Niterói Empreendedora"
	programaAcredita = "Acredita no Primeiro Passo"
)

// PerfilEntrada é a entrada própria do módulo: o mínimo que as regras de
// crédito precisam do perfil de elegibilidade (CRED-02). Nenhum campo novo
// é pedido ao usuário — tudo vem do perfil existente (regra 6).
type PerfilEntrada struct {
	TipoEntidade             string
	FaturamentoAnualCentavos int64
	Municipio                string
	InscritoCadUnico         bool
	SocioMulher              bool
}

// ItemChecklist é um documento do checklist fixo de um programa, cruzado
// somente com o que já está no perfil local — nunca com portal de terceiro
// (verificação automática de certidão é CRED-06, fora desta entrega).
type ItemChecklist struct {
	Documento string
	Presente  bool
}

// ResultadoMatch é o resultado da avaliação de um programa para um perfil.
// Todo valor monetário é int64 em centavos e toda taxa é int64 em centésimos
// de ponto percentual (regra 1 Anti-Float): 1975 = 19,75% ao ano.
type ResultadoMatch struct {
	Programa              string
	Descricao             string
	FonteLegal            string
	Elegivel              bool
	PrioridadeMulher      bool
	CriteriosAtendidos    []string
	CriteriosNaoAtendidos []string
	ValorTexto            string
	ValorEstimadoCentavos *int64
	// CustoEfetivoCentesimos é nil quando a taxa não é calculável — nesse
	// caso a interface mostra "taxa não disponível", nunca um número
	// inventado (lacuna 2 do contrato).
	CustoEfetivoCentesimos *int64
	// CustoTexto descreve o custo em linguagem popular ("teto", "juros
	// zero"); vazio quando o custo não é calculável.
	CustoTexto string
	// Nota registra divergências conhecidas do valor exibido (lacuna 1 do
	// contrato); vazio quando não há ressalva.
	Nota      string
	Checklist []ItemChecklist
}

// AvaliarTodos avalia o perfil contra os 3 programas do catálogo, na ordem
// fixa do catálogo. taxaSelicCentesimos é a SELIC de CRED-04 (centésimos de
// ponto percentual); nil significa "taxa indisponível" — nesse caso os
// programas que dependem dela saem com custo não calculável e nunca bloqueiam
// a avaliação inteira por falha externa.
func AvaliarTodos(perfil PerfilEntrada, taxaSelicCentesimos *int64) []ResultadoMatch {
	return []ResultadoMatch{
		avaliarPronampe(perfil, taxaSelicCentesimos),
		avaliarNiteroiEmpreendedora(perfil),
		avaliarAcreditaPrimeiroPasso(perfil),
	}
}

// PrecisaTaxaSelic diz se algum programa do catálogo precisa da taxa para
// este perfil: só o Pronampe usa a SELIC, e só quando o perfil é do porte
// que ele atende. O consumidor (pkg/creditportal) usa isto para não chamar
// a fonte externa à toa.
func PrecisaTaxaSelic(perfil PerfilEntrada) bool {
	return tipoEntidadePronampe(perfil.TipoEntidade)
}

// Ranquear ordena os resultados: elegíveis com custo calculável primeiro
// (crescente), depois elegíveis sem custo calculável, por último os não
// elegíveis. A ordem relativa dentro de cada grupo é preservada.
func Ranquear(resultados []ResultadoMatch) []ResultadoMatch {
	ordenado := make([]ResultadoMatch, len(resultados))
	copy(ordenado, resultados)
	sort.SliceStable(ordenado, func(i, j int) bool {
		grupoI, grupoJ := grupoRanque(ordenado[i]), grupoRanque(ordenado[j])
		if grupoI != grupoJ {
			return grupoI < grupoJ
		}
		if grupoI == 0 {
			return *ordenado[i].CustoEfetivoCentesimos < *ordenado[j].CustoEfetivoCentesimos
		}
		return false
	})
	return ordenado
}

// grupoRanque classifica o resultado nos três blocos do ranqueamento:
// 0 = elegível com custo calculável, 1 = elegível sem custo calculável,
// 2 = não elegível.
func grupoRanque(resultado ResultadoMatch) int {
	if !resultado.Elegivel {
		return 2
	}
	if resultado.CustoEfetivoCentesimos == nil {
		return 1
	}
	return 0
}

// avaliarPronampe aplica a regra fixa do Pronampe: atende MEI, ME e EPP.
// O custo exibido é um teto (SELIC + até 6 pontos percentuais ao ano) — o
// banco pode cobrar menos. Fonte: Lei 13.999/2020, alterada pela MP 1.355/2026.
func avaliarPronampe(perfil PerfilEntrada, taxaSelicCentesimos *int64) ResultadoMatch {
	elegivel := tipoEntidadePronampe(perfil.TipoEntidade)
	resultado := ResultadoMatch{
		Programa:         programaPronampe,
		Descricao:        "Crédito do governo federal para pequenos negócios, emprestado por bancos comuns.",
		FonteLegal:       "Lei 13.999/2020, alterada pela MP 1.355/2026",
		Elegivel:         elegivel,
		PrioridadeMulher: perfil.SocioMulher,
		ValorTexto:       "Até 30% do faturamento anual",
		Checklist: []ItemChecklist{
			{Documento: "Comprovante de inscrição (CNPJ ou MEI)", Presente: elegivel},
			{Documento: "Faturamento anual informado no perfil", Presente: perfil.FaturamentoAnualCentavos > 0},
			{Documento: "Cadastro aberto no banco que vai emprestar o dinheiro", Presente: false},
		},
	}
	if elegivel {
		resultado.CriteriosAtendidos = []string{"Seu negócio é MEI, ME ou EPP — tipos aceitos pelo Pronampe."}
	} else {
		resultado.CriteriosNaoAtendidos = []string{"O Pronampe atende MEI, ME e EPP; seu perfil indica outro tipo de negócio."}
	}
	if elegivel && perfil.FaturamentoAnualCentavos > 0 {
		// "30% do faturamento" em inteiro, nunca faturamento * 0.3 (regra 1).
		valor := perfil.FaturamentoAnualCentavos * 30 / 100
		resultado.ValorEstimadoCentavos = &valor
	}
	if taxaSelicCentesimos != nil {
		custo := *taxaSelicCentesimos + 600
		resultado.CustoEfetivoCentesimos = &custo
		resultado.CustoTexto = "Teto de " + formatarTaxa(custo) +
			" (SELIC de hoje + até 6 pontos por ano — o banco pode cobrar menos)"
	}
	return resultado
}

// avaliarNiteroiEmpreendedora aplica a regra fixa do programa municipal:
// negócio no município de Niterói (comparação sem acento e sem caixa).
// Juros zero. O valor é o texto do RF-20, com nota explícita de que é valor
// de referência — pode divergir do edital vigente (lacuna 1 do contrato).
func avaliarNiteroiEmpreendedora(perfil PerfilEntrada) ResultadoMatch {
	elegivel := normalizarTexto(perfil.Municipio) == "niteroi"
	custoJurosZero := int64(0)
	resultado := ResultadoMatch{
		Programa:               programaNiteroi,
		Descricao:              "Programa da Prefeitura de Niterói que empresta dinheiro sem cobrar juros.",
		FonteLegal:             "Lei Municipal 3.973/2024, Decreto 223/2025",
		Elegivel:               elegivel,
		PrioridadeMulher:       perfil.SocioMulher,
		ValorTexto:             "Até R$ 200 mil",
		Nota:                   "Valor de referência, sujeito a confirmação junto ao edital vigente.",
		CustoEfetivoCentesimos: &custoJurosZero,
		CustoTexto:             "0% de juros ao ano (juros zero)",
		Checklist: []ItemChecklist{
			{Documento: "Comprovante de vínculo do negócio com Niterói", Presente: elegivel},
			{Documento: "Comprovante de inscrição (CNPJ ou MEI)", Presente: perfil.TipoEntidade != ""},
			{Documento: "Documento de identificação com foto do responsável", Presente: false},
		},
	}
	if elegivel {
		resultado.CriteriosAtendidos = []string{"Seu perfil informa que o negócio fica em Niterói."}
	} else if perfil.Municipio == "" {
		resultado.CriteriosNaoAtendidos = []string{"Seu perfil ainda não informa o município do negócio."}
	} else {
		resultado.CriteriosNaoAtendidos = []string{
			fmt.Sprintf("O negócio precisa ficar em Niterói; seu perfil informa o município %q.", perfil.Municipio),
		}
	}
	return resultado
}

// avaliarAcreditaPrimeiroPasso aplica a regra fixa do programa federal para
// famílias do CadÚnico. A taxa não foi confirmada em fonte confiável
// (lacuna 2 do contrato): o custo fica nil e a interface mostra "taxa não
// disponível" — nunca um número inventado.
func avaliarAcreditaPrimeiroPasso(perfil PerfilEntrada) ResultadoMatch {
	elegivel := perfil.InscritoCadUnico
	resultado := ResultadoMatch{
		Programa:         programaAcredita,
		Descricao:        "Programa do governo federal para famílias do CadÚnico que estão começando um negócio próprio.",
		FonteLegal:       "Lei 14.995/2024",
		Elegivel:         elegivel,
		PrioridadeMulher: perfil.SocioMulher,
		ValorTexto:       "Cerca de R$ 6 mil (valor fixo do programa)",
		Checklist: []ItemChecklist{
			{Documento: "Inscrição atualizada no CadÚnico", Presente: perfil.InscritoCadUnico},
			{Documento: "Documento de identificação com foto do responsável", Presente: false},
			{Documento: "Comprovante de residência", Presente: false},
		},
	}
	if elegivel {
		resultado.CriteriosAtendidos = []string{"Seu perfil confirma inscrição no CadÚnico."}
	} else {
		resultado.CriteriosNaoAtendidos = []string{
			"O programa é para quem está inscrito no CadÚnico; seu perfil não confirma essa inscrição.",
		}
	}
	return resultado
}

// tipoEntidadePronampe diz se o tipo de entidade é atendido pelo Pronampe.
func tipoEntidadePronampe(tipo string) bool {
	switch tipo {
	case "MEI", "ME", "EPP":
		return true
	default:
		return false
	}
}

// mapaAcentos cobre os acentos comuns de nomes de município brasileiros.
var mapaAcentos = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n',
}

// normalizarTexto deixa o texto pronto para comparação: sem espaços nas
// pontas, minúsculo e sem acento. Cobre "Niterói", "NITERÓI" e "niteroi".
func normalizarTexto(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var sb strings.Builder
	for _, r := range s {
		if sem, ok := mapaAcentos[r]; ok {
			r = sem
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// formatarTaxa traduz centésimos de ponto percentual em texto legível:
// 1975 -> "19,75% ao ano". Só aritmética inteira (regra 1).
func formatarTaxa(centesimos int64) string {
	return fmt.Sprintf("%d,%02d%% ao ano", centesimos/100, centesimos%100)
}
