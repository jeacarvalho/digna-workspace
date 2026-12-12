// Package domain contém as entidades e regras puras do Motor de Indicadores
// Econômico-Financeiros. Por definição (REGRAS_PROJETO.md, regra 4), este
// pacote não importa sql, http nem framework algum — apenas a biblioteca
// padrão de formatação/strings.
package domain

import (
	"context"
	"fmt"
	"strings"
)

// FonteBCBSGS identifica a fonte oficial do indicador SELIC: série 432 do
// Sistema Gerenciador de Séries Temporais (SGS) do Banco Central do Brasil.
const FonteBCBSGS = "BCB SGS 432"

// Indicator representa um indicador econômico-financeiro coletado de fonte
// oficial. A taxa é armazenada como int64 em centésimos de ponto percentual
// (regra 1 Anti-Float): 1375 = 13,75% ao ano. DataReferencia é a data de
// referência publicada pela fonte (DD/MM/YYYY); ColetadoEm é o instante
// local da coleta em segundos desde a época Unix — os dois nunca se confundem.
type Indicator struct {
	TaxaCentesimos int64
	DataReferencia string
	ColetadoEm     int64
	Fonte          string
}

// SelicRepository abstrai a coleta da taxa SELIC meta junto à fonte oficial
// (implementação real: BCB SGS via HTTP). Duas implementações: real + fake de
// teste — mesmo padrão de "repositório trocável" de modules/integrations.
type SelicRepository interface {
	BuscarTaxaSELIC(ctx context.Context) (Indicator, error)
}

// IndicatorCache abstrai o cache local do último indicador coletado.
// Obter devolve nil (sem erro) quando não há valor em cache nenhum.
type IndicatorCache interface {
	Obter(ctx context.Context) (*Indicator, error)
	Salvar(ctx context.Context, ind Indicator) error
}

// ParseTaxaSELIC converte a string decimal devolvida pelo BCB (ex.: "13.75")
// em centésimos de ponto percentual (1375), sem passar por float (regra 1).
// O parsing é manual: separa por ponto, valida a parte inteira e até 2 dígitos
// decimais, e combina tudo como inteiros. Formato inesperado (mais de 2 casas
// decimais, vírgula, sinal, espaço, vazio, não dígito, overflow) é erro
// explícito — nunca valor truncado ou inventado em silêncio.
func ParseTaxaSELIC(valor string) (int64, error) {
	if valor == "" {
		return 0, fmt.Errorf("ParseTaxaSELIC: string vazia não é um formato válido")
	}

	parteInteira, parteFracionaria, temPonto := strings.Cut(valor, ".")
	if parteInteira == "" {
		return 0, fmt.Errorf("ParseTaxaSELIC: %q sem parte inteira", valor)
	}
	if temPonto && parteFracionaria == "" {
		return 0, fmt.Errorf("ParseTaxaSELIC: %q sem dígitos após o ponto", valor)
	}
	if len(parteFracionaria) > 2 {
		return 0, fmt.Errorf("ParseTaxaSELIC: %q tem %d casas decimais, esperado até 2", valor, len(parteFracionaria))
	}

	inteira, err := paraInteiro("parte inteira", parteInteira)
	if err != nil {
		return 0, fmt.Errorf("ParseTaxaSELIC: %w (em %q)", err, valor)
	}
	frac, err := paraInteiro("parte decimal", parteFracionaria)
	if err != nil {
		return 0, fmt.Errorf("ParseTaxaSELIC: %w (em %q)", err, valor)
	}
	if len(parteFracionaria) == 1 {
		frac *= 10
	}

	return inteira*100 + frac, nil
}

// paraInteiro converte uma sequência de dígitos em int64 sem float. Detecta
// overflow explicitamente em vez de deixar o número enrolar em silêncio.
func paraInteiro(nome string, digitos string) (int64, error) {
	var n int64
	for _, r := range digitos {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("%s %q não é sequência de dígitos", nome, digitos)
		}
		d := int64(r - '0')
		if n > (1<<63-1-d)/10 {
			return 0, fmt.Errorf("%s %q excede o limite de int64", nome, digitos)
		}
		n = n*10 + d
	}
	return n, nil
}

// FormatarTaxa traduz centésimos de ponto percentual em texto legível com
// vírgula decimal ("1375" -> "13,75"), sem float (regra 1).
func FormatarTaxa(centesimos int64) string {
	return fmt.Sprintf("%d,%02d", centesimos/100, centesimos%100)
}

// Interpretar traduz o indicador em uma frase em linguagem simples (regra 5
// Pedagogia social / regra 7 Laicidade): sem jargão de mercado financeiro e
// sem conteúdo religioso. Função pura e determinística — nunca um modelo de
// IA decidindo o texto.
func Interpretar(ind Indicator) string {
	return fmt.Sprintf(
		"Hoje, para comparar, o governo cobra %s%% ao ano pela taxa básica de juros (Selic), "+
			"segundo o Banco Central, valendo a partir de %s. "+
			"Na prática: quando essa taxa está alta, empréstimos e compras a prazo ficam mais caros; "+
			"quando está baixa, ficam mais baratos.",
		FormatarTaxa(ind.TaxaCentesimos), ind.DataReferencia,
	)
}
