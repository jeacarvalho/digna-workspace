# Observações datadas de ferramentas/modelos

> **O que isto é:** um log de observações com data, não doutrina do método. Benchmarks,
> candidatos de modelo e números de uso/quota aqui ficam obsoletos rápido — modelo some do
> catálogo, preço muda, versão de CLI muda de comportamento. Antes de usar qualquer linha deste
> arquivo como base de decisão, revalide a data contra a realidade atual (catálogo, quota, help
> da CLI). `FERRAMENTAS.md` mantém só os princípios estáveis de seleção de papel/ferramenta e
> aponta para este arquivo quando o leitor quiser o histórico de observações.
>
> **Como manter:** adicionar uma entrada nova com a data da observação, sem apagar as antigas —
> o valor deste arquivo é mostrar como o catálogo mudou ao longo do tempo. Se uma observação
> virar prática comprovada e estável, promover o aprendizado (não o número datado) para
> `FERRAMENTAS.md`.

## Candidatos observados para avaliação (09/12/2026)

Estes identificadores apareceram nos catálogos desta estação; **não** são preços nem promessa de
qualidade. São candidatos para ensaio controlado e podem desaparecer ou mudar:

| Papel potencial | Candidato observado | Evidência/limite |
|---|---|---|
| Executor mecânico | `opencode-go/mimo-v2.6-flash` | Usado com sucesso no ajuste sintético FIS-05B1-C2. Isso valida apenas aquela tarefa; custo relativo não foi medido nesta sessão. |
| Executor rotineiro | `opencode-go/glm-5.3-flash`; `gemini-4-hydrogen-low` no Antigravity | Apareceram nos catálogos locais. Qualidade, custo efetivo e consumo comparativo não foram medidos. |
| Planejamento/revisão | Modelos de capacidade/raciocínio alta oferecidos naquele momento por Codex, OpenCode ou Antigravity | Escolher conforme tarefa, contexto, quota e independência do executor; não fixar marca ou identificador. |

Antes de chamar qualquer candidato, conferir novamente catálogo/quota. Para declarar um modelo
“mais barato e bom”, acumular entregas comparáveis: critério de aceite, revisão, falhas/retries,
tempo e custo ou quota consumida. Sem esses dados, chamá-lo apenas de candidato.

## Benchmark comparativo observado (09/12/2026)

O ensaio usou duas fixtures sintéticas idênticas para todos os modelos: (1) planejar uma carga
fiscal sem autorização operacional; (2) revisar um diff com seis defeitos conhecidos. Nada foi
executado no Observatório.

| Cliente/modelo | Planejamento | Revisão |
|---|---|---|
| Codex CLI gpt-6-luna | Plano conciso, cobriu limites, proveniência, CI, SQLite e chaves CNPJ. | Encontrou 4/6 defeitos: deixou passar a escrita direta sem autorização no banco de produção e o caso de SUM() sem linhas. |
| Antigravity gemini-4-neon-high | Cobriu gates e riscos; exagerou algumas afirmações de SQLite que o cenário não comprovava. | Encontrou 6/6 defeitos. |
| Antigravity claude-opus-5-5-high | Plano abrangente, mas introduziu critérios não sustentados, como exigir igualdade entre os totais das duas chaves CNPJ. | Encontrou 6/6 defeitos. |

Os seis pontos do diff eram: escrita direta na origem; snapshot copiando só .db; CNPJ de 8 dígitos
gravado em credor_pj; soma de visões paralelas; publicação antes do commit; e SUM() sem tratamento
de NULL. Este resultado é evidência de uma amostra pequena, não ranking geral. Em tarefas de
risco, revisar também fatos adicionados pelo modelo que não estejam no contexto fornecido.

Uso observado, sem preço em moeda: as duas chamadas Codex Luna reportaram 52.389 tokens de entrada
(25.344 em cache) e 1.608 de saída no total; o cliente não informou custo monetário. Entre consultas
de quota Antigravity antes/depois, a janela de cinco horas variou de Gemini 97,5% para 96,4% e de
Claude/GPT 100% para 86,6%; a janela semanal variou de 98,63% para 98,60% e de 100% para 93,28%,
respectivamente. São saldos agregados, arredondados e potencialmente afetados por uso concorrente;
não atribuir a variação exata a cada chamada nem registrá-la como quota permanente. Latência não foi
cronometrada de forma controlada; chamadas variaram de dezenas de segundos a cerca de dois minutos.

Limite de catálogo OpenAI observado: a documentação oficial recomenda GPT-6 Luna para tarefas
pequenas e GPT-6.2 Astra para trabalho complexo, mas a disponibilidade difere por produto
(https://developers.openai.com/api/docs/guides/model-selection). O comando local codex debug models
mostrou gpt-6-luna e gpt-5.6-luna como modelos selecionáveis. A tentativa com gpt-6.2-astra falhou
antes da geração: modelo não suportado para a autenticação ChatGPT desta CLI. Não inferir catálogo
do Codex a partir do catálogo da API; usar codex debug models e escolher um ID visível para a conta.
O resultado deste ensaio não compara um modelo premium OpenAI.
