# Template — Histórico FinOps (custo e desvios medidos por tarefa)

> **Como usar:** opcional. Copiar para a raiz do projeto como
> `docs/custos-e-contexto/HISTORICO_FINOPS.md` quando o volume de tarefas via modelo pago
> justificar comparar ao longo do tempo — não é obrigatório abrir isso num projeto pequeno
> ou que não usa API paga. Alimentar **uma linha por tarefa concluída**, usando os dados já
> exigidos pela seção 8 de `OPENROUTER.md` (ou o equivalente do provedor em uso).
>
> O objetivo não é vigiar gasto por vigiar: é a evidência que sustenta o princípio do método
> "evoluir pelo uso real, não por especulação" (`README.md` da raiz deste repositório). Sem
> um registro acumulado, decisões como troca de modelo, abreviar o contrato ou abandonar uma
> regra ficam só no "parece que ficou mais rápido" — a mesma armadilha que `OPENROUTER.md` §5
> já aponta para cache.

Mesmo sem abrir este ledger, a seção 9 de cada contrato
(`docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`, "Parecer da revisão") já registra a telemetria
mínima do método — falhas de validação, se escalou, se o revisor achou defeito real — porque o
revisor a preenche como parte do próprio fluxo, não como tarefa extra. Isso não substitui este
ledger quando o volume de tarefas pagas justificar o detalhe de tokens/custo, mas garante que
as perguntas da seção "O que observar ao longo do tempo" sempre têm alguma evidência para
responder, mesmo num projeto pequeno que nunca abriu este arquivo — basta reler os contratos
em `docs/contratos/`.

## Quando preencher

Depois da seção 8 do contrato da tarefa (`TEMPLATE_CONTRATO_TAREFA.md`, "Evidência necessária
antes do commit"). Não precisa ser na mesma sessão nem antes do commit — só antes de esquecer
os números.

## Linha por tarefa

| Data | Item (backlog) | Ferramenta/modelo | Papel | Entrada (tokens) | Cache hit | Saída (tokens) | Custo (US$) | Tempo (min) | Falhas de validação | Resultado |
|---|---|---|---|---|---|---|---|---|---|---|
| `<AAAA-MM-DD>` | `<PREFIXO-NN>` | `<ferramenta/modelo>` | `<planejador/executor/revisor>` | `<n ou "não informado">` | `<% ou "não informado">` | `<n ou "não informado">` | `<valor ou "não informado">` | `<n>` | `<0, 1, 2+>` | `<aprovado / bloqueado / escalado>` |

Campo ausente é **"não informado"**, nunca presumido como zero — mesma regra de
`OPENROUTER.md` §8. Uma tarefa que passou pela ponte manual (Copilot/Gemini,
`TEMPLATE_PONTE_MANUAL.md`) não tem tokens/custo mensuráveis: registrar só data, item,
ferramenta, papel, tempo e resultado.

## O que observar ao longo do tempo (revisão periódica, não tarefa a tarefa)

Reler esta tabela de tempos em tempos — não a cada linha — e perguntar:

- O contrato de 8 campos está evitando retrabalho de fato (poucas "falhas de validação"), ou
  o tempo do planejador para escrevê-lo supera o que ele evita nesta escala de projeto?
- Tarefas pequenas estão recebendo o mesmo peso de processo que tarefas grandes, sem isso
  ter reduzido falha nenhuma — sinal de que a proporcionalidade da nota em
  `TEMPLATE_CONTRATO_TAREFA.md` precisa de ajuste?
- A ferramenta barata está escalando para a cara (`FERRAMENTAS.md`) com que frequência, e em
  que tipo de tarefa — é previsível, ou é sempre surpresa?
- Alguma regra do método (sessão nova por tarefa, revisão a frio, dois campos de
  verificação do contrato) está custando mais, neste projeto específico, do que o defeito
  que ela evita?

Uma resposta aqui que sugira mudar o **método em si** (não as regras deste projeto) vai para
quem mantém `metodo-ia-dev`, não só para o `REGRAS_PROJETO.md` local — ver "Princípio
central" no `README.md` da raiz deste repositório.
