# Contrato Executável de Tarefa — ING-05

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.
>
> **Correção de causa raiz em relação ao registrado em `BACKLOG.md`:** o item foi registrado
> pela revisão a frio de `GOV-01` com causa provável "falta `ORDER BY` explícito na query". Por
> leitura direta do código (`sqlite_fiscal_adapter.go`), a query **já tem**
> `ORDER BY e.id, p.id` (linha 77) — essa parte está correta. A causa raiz real é outra, mais a
> frente no mesmo método: ver abaixo.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-05`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 (junto com `ING-03`/
`ING-04`, ver `BACKLOG.md`).

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md` seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-05.md \
  "Execute exatamente o contrato anexado (ING-05). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão anterior.

**Contexto mínimo necessário:**
`modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go` (método
`LoadEntries`, linhas 52-151), `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter_test.go`
(teste `TestSQLiteFiscalAdapter_LoadEntries`, linhas 129-171).

**Causa raiz real, confirmada por leitura direta do código (não é hipótese, e corrige a
hipótese original do backlog):**

`LoadEntries` roda uma query SQL correta, com `ORDER BY e.id, p.id` explícito (linha 68-78).
Mas o resultado é acumulado num `map[int64]*domain.EntryDTO` (`entriesMap`, linha 86) enquanto
as linhas são lidas (ordem correta, vinda do SQL) — e depois, para montar o slice de retorno, o
código **itera sobre esse mapa** (linhas 145-148):
```go
result := make([]domain.EntryDTO, 0, len(entriesMap))
for _, entry := range entriesMap {
	result = append(result, *entry)
}
```
A ordem de iteração de um `map` em Go é **intencionalmente aleatória** a cada execução — o SQL
devolve as linhas na ordem certa, mas essa ordem é jogada fora na conversão para `map` e nunca
recuperada. O teste `TestSQLiteFiscalAdapter_LoadEntries` assume `entries[0]` é o lançamento de
menor `id` ("Venda à vista", inserido primeiro na fixture) — passa na maioria das execuções
(mapas pequenos frequentemente iteram na ordem de inserção por acaso, mas isso não é garantido),
e falha de forma intermitente quando a ordem de iteração do runtime calha de ser outra.
Confirmado no log real de CI citado no achado original (`GOV-01`, run `48994704682`): `Entry 1
Description = Compra de material, want 'Venda à vista'` — exatamente a troca de ordem prevista
por esta causa raiz.

**Objetivo único e verificável:** fazer `LoadEntries` devolver os lançamentos na mesma ordem que
a query SQL já define (`ORDER BY e.id, p.id`), de forma determinística em toda execução, sem
depender da ordem de iteração de um `map`.

**Não-objetivos:**

- Não mudar a query SQL (já está correta).
- Não mudar a assinatura pública de `LoadEntries` nem a estrutura de `domain.EntryDTO`/
  `domain.PostingDTO`.
- Não "corrigir" o teste para não depender de ordem (ex. comparar por conjunto) — a ordem É um
  contrato observável razoável aqui (lançamentos contábeis devem aparecer em ordem cronológica/
  de criação para quem lê um extrato), então a correção certa é no código de produção, não
  relaxar a asserção do teste.
- Não tratar `ING-03`/`ING-04`/`ING-06`/`ING-07` neste contrato (um contrato, um item).

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — corrigir só a ordem dos
  "entries" (nível superior) mas esquecer que `postings` dentro de cada entry também podem vir
  fora de ordem se alguma estrutura intermediária reordenar. Mitigação: confirmar, por leitura,
  que `entry.Postings` é um slice (`[]domain.PostingDTO`, linha 113) que recebe `append` direto
  na ordem de leitura das linhas (linha 137) — já está correto, não precisa de mudança; só o
  nível de `entriesMap` → `result` tem o problema.
- *Navalha de Occam:* manter um slice adicional de IDs na ordem de primeira aparição (ex.
  `order := make([]int64, 0, ...)`, com `append(order, entryID)` só no bloco `if !exists`, linha
  106-116), e no final montar `result` iterando `order` e buscando em `entriesMap[id]`, em vez
  de `for _, entry := range entriesMap`. Não trocar a estrutura de dados inteira (ex. não trocar
  `map` por um slice-e-busca-linear) — é a menor mudança que resolve o problema.

## 2. Arquivos prováveis de alteração

**Pode alterar (autorização nominal, motivo: é o próprio objetivo de `ING-05`; regra 14 não se
aplica ao código de produção; o teste em si NÃO deve ser alterado — ver não-objetivos):**

- `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go` — método
  `LoadEntries` (linhas 52-151): adicionar o rastreamento de ordem de inserção e usá-lo para
  montar `result` de forma determinística.

**Somente leitura:** `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter_test.go`
(o teste não deve mudar — se a correção não fizer o teste passar de forma consistente sem
alterá-lo, é sinal de que a causa raiz entendida está incompleta: parar e reportar BLOQUEIO, não
relaxar a asserção); qualquer outro arquivo do módulo; `.golangci.yml`, `.github/workflows/ci.yml`,
`Makefile`.

**Dependências novas autorizadas:** nenhuma.

**Baseline:** `main` em `8905f63`.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 8** (sem abstração especulativa): não criar uma estrutura de "resultado ordenado"
  genérica — é um slice de IDs, nada mais.
- **Regra 9** (lint): `golangci-lint run --new-from-rev=origin/main` sobre o arquivo alterado.
- **Regra 10** (cobertura): o teste existente já cobre isso — não precisa de teste novo, mas a
  correção deve fazer `go test -count=20` passar de forma consistente (prova de que não é mais
  intermitente).
- **Regra 11** (segredo): `gitleaks protect --staged -v` antes do commit.
- **Regra 14**: aplicável ao teste (somente leitura, não alterar) — já coberto acima.

## 4. Semântica dos dados

A ordem dos lançamentos contábeis retornados por `LoadEntries` deve corresponder à ordem
cronológica/de criação definida pela query (`ORDER BY e.id, p.id`) — isso é parte do contrato
observável do método (um extrato contábil em ordem aleatória seria incorreto para quem lê),
não um detalhe de implementação a relaxar no teste.

## 5. Comandos exatos de validação

1. **Pré-validação (confirma a intermitência antes da correção):**
   ```bash
   cd modules/accountant_dashboard
   go test -run TestSQLiteFiscalAdapter_LoadEntries -count=20 -v ./... 2>&1 | grep -c FAIL
   # pode ser 0 numa rodada local (o bug é probabilístico, não garantido a cada execução) — não
   # é bloqueante não reproduzir localmente; a causa raiz já está confirmada por leitura de
   # código e pelo log real de CI citado acima.
   ```
2. **Construção e teste, depois da correção:**
   ```bash
   cd modules/accountant_dashboard
   go build ./...
   go test -run TestSQLiteFiscalAdapter_LoadEntries -count=20 -v ./... 2>&1 | tail -30
   # esperado: 20/20 passam, sem nenhuma falha de ordem
   go test ./... 2>&1 | grep -E "^(ok|FAIL)"
   # esperado: mesmo resultado de antes, exceto o próprio teste agora estável
   ```
3. **Efeito externo:** nenhum.
4. **Validações posteriores:** abrir PR, confirmar CI real.
5. **Repetível pelo revisor:**
   ```bash
   go test -count=20 ./...
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `LoadEntries` devolve os lançamentos na mesma ordem da query SQL (`ORDER BY e.id, p.id`),
      de forma determinística, sem depender de iteração de `map`. Corrigido com um slice
      `entryOrder` que rastreia a ordem de primeira aparição de cada `entryID`.
- [x] `go test -run TestSQLiteFiscalAdapter_LoadEntries -count=20` passa 20/20. Confirmado pelo
      executor e por este orquestrador de forma independente (30/30 em execução própria).
- [x] O arquivo de teste (`sqlite_fiscal_adapter_test.go`) não foi alterado. Confirmado — diff
      restrito a `sqlite_fiscal_adapter.go`.
- [x] Nenhuma mudança na assinatura pública de `LoadEntries` ou nas estruturas `EntryDTO`/
      `PostingDTO`. Confirmado.
- [x] `golangci-lint run --new-from-rev=origin/main` — 0 achados novos. Confirmado.
- [x] `gitleaks protect --staged -v` — sem achado. Confirmado.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: a correção exigir alterar o teste para passar (sinal de que a
causa raiz entendida está incompleta ou de que a expectativa de ordem do teste está errada —
decisão de negócio, não técnica, cabe ao usuário); ou se `go test -count=20` ainda falhar de
forma intermitente depois da correção (sinal de outra fonte de não-determinismo não identificada
aqui, possivelmente na própria query SQL ou no SQLite).

## 8. Evidência necessária antes do commit

- Diff do arquivo alterado.
- Saída de `go test -run TestSQLiteFiscalAdapter_LoadEntries -count=20 -v`, mostrando 20/20.
- Link do run de CI real.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

**Execução:** OpenCode/`opencode-go/glm-5.3-flash` — parou antes do commit/push/PR, conforme
instruído. **Reproduziu a intermitência localmente antes da correção** (5 falhas em 20
execuções), não dependeu só do log de CI já conhecido — evidência mais forte do que a disponível
em `ING-00`/`ING-01`.

**Diff:** único arquivo de produção (`sqlite_fiscal_adapter.go`, +9/-3) — slice `entryOrder`
rastreando a ordem de primeira aparição de cada `entryID` (populado só no bloco `if !exists`,
sem custo extra por posting), usado para montar `result` em vez de iterar `entriesMap`. Query
SQL, assinatura pública e `domain.EntryDTO`/`PostingDTO`: inalterados. Teste: intocado.

**Verificação independente deste orquestrador:**
- `go build ./...`: OK.
- `go test -run TestSQLiteFiscalAdapter_LoadEntries -count=30 -v`: **0 falhas em 30 execuções**
  (acima das 20 exigidas pelo contrato, para mais margem).
- **Prova de que o bug existia:** revertido temporariamente o fix (`git stash`), rodado
  `-count=30` de novo: **4 falhas em 30 execuções**, confirmando a intermitência original.
  Restaurado o código (`git stash pop`).
- `golangci-lint run --new-from-rev=origin/main`: 0 achados.
- Diff do arquivo de teste: vazio — confirmado que o teste não foi tocado.

**Veredito: APROVADO.** Correção da causa raiz real (não a hipótese original do backlog, que
estava incompleta) — ordem de iteração de `map` descartando a ordem já correta do SQL. Mínima,
mecânica, sem tocar o teste, com intermitência reproduzida e eliminada de forma comprovada tanto
pelo executor quanto por este orquestrador de forma independente.
