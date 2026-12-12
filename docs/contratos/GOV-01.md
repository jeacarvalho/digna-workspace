# Contrato Executável de Tarefa — GOV-01

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`. Nasce da avaliação do
> sistema feita com a skill `economia-solidaria-ideacao` (12/12/2026): o domínio de decisão de
> assembleia já existe, real e persistido, mas nunca foi exposto em nenhuma tela.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `GOV-01`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 ("execute").

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash`. Provedor/plano
aprovado nominalmente pelo responsável do projeto em 12/12/2026, registrado em
`REGRAS_PROJETO.md` seção 2 — ver nota datada sobre ausência de dado real nesta fase do projeto
(classe de trabalho "rotineiro com alguma análise" por `FERRAMENTAS.md`). `digna-workspace` não
tem `.opencode/agents/` próprio — nenhum `--agent` nomeado, usa o agente padrão da instalação.

**Quota/custo:** não verificado antes da chamada (catálogo `opencode-go` sem comando de saldo
confirmado nesta estação); registrar resultado/custo observado após a chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/GOV-01.md \
  "Execute exatamente o contrato anexado (GOV-01). Pare se a baseline ou o escopo divergirem."
```

**Revisor frio escolhido:** mesmo padrão de `ING-00`/`ING-01`/`ING-02` — agente novo sem o
contexto desta sessão, rodando os comandos da seção 5 por conta própria.

**Contexto mínimo necessário:** `modules/core_lume/pkg/governance/governance.go`,
`modules/core_lume/internal/service/decision_service.go`,
`modules/core_lume/internal/repository/sqlite.go` (seção `SQLiteDecisionRepository`),
`modules/core_lume/internal/domain/entities.go` (tipo `Decision`), `modules/ui_web/main.go`
(padrão de registro de handler opcional, ver `helpHandler`), `modules/ui_web/internal/handler/
base_handler.go`, um handler existente como referência de estilo
(`modules/ui_web/internal/handler/cash_handler.go` ou `help_handler.go`).

**Roteamento OpenRouter, quando aplicável:** não aplicável se o executor ficar nesta sessão.

**Achado que origina esta tarefa (investigação feita antes deste contrato):**

A avaliação com a skill `economia-solidaria-ideacao` apontou a falta de uma tela para registrar e
consultar decisões de assembleia (critério "mecanismo explícito de prestação de contas" e
"transparência radical"). A investigação do código revelou que esse domínio **já existe, real e
persistido em SQLite** — não precisa ser criado do zero:

- `modules/core_lume/internal/domain/entities.go:59-69` — tipo `Decision` (`EntityID`, `Title`,
  `Content`, `ContentHash`, `Status`, `DecisionDate`, `CreatedAt`, `UpdatedAt`).
- `modules/core_lume/internal/repository/interfaces.go:17-22` — interface `DecisionRepository`
  (`Save`, `FindByHash`, `UpdateStatus`, `FindByEntity`).
- `modules/core_lume/internal/repository/sqlite.go:178-293` — `SQLiteDecisionRepository`,
  implementação real via `LifecycleManager` (conexão por entidade, regra 2 — soberania de dados).
- `modules/core_lume/internal/service/decision_service.go` — `DecisionService`
  (`RecordDecision`, `GetDecisionByHash`).
- `modules/core_lume/pkg/governance/governance.go` — `Service` (API pública do pacote,
  `NewService(lm)`, `RecordDecision`, `GetDecisionByHash`, `UpdateDecisionStatus`).

Confirmado por `grep` em todo `modules/ui_web/` e em `main.go`: **nenhum** desses símbolos é
referenciado em lugar nenhum. É código completo, sem nenhum teste (`find` não encontrou nenhum
arquivo `*decision*test*` nem `*governance*test*`), nunca alcançado em produção.

**Achado relacionado, explicitamente fora de escopo (ver seção "Não-objetivos"):** o módulo
`modules/distribution` tem seu próprio tipo `domain.AssemblyDecision` e `AssemblyRepository`,
conceitualmente parecido mas **desconectado** deste `governance.Decision` — e é implementado só
em memória (`MockAssemblyRepository`, `modules/distribution/internal/repository/mock.go`), nunca
em SQLite. Unificar os dois conceitos ou persistir o lado de `distribution` é uma decisão de
arquitetura maior, candidata a um item de backlog próprio (`GOV-02`), não parte deste contrato.

**Objetivo único e verificável:**

Expor o `governance.Service` já existente (`core_lume/pkg/governance`) numa tela nova de
`ui_web`, para que qualquer sessão autenticada da entidade possa:

1. Registrar uma nova decisão de assembleia (título + conteúdo da ata) — usa `RecordDecision`.
2. Listar as decisões já registradas da entidade, com status visível — usa `FindByEntity`
   (expor via um novo método em `governance.Service`, que hoje só tem `GetDecisionByHash`, não
   uma listagem; ver seção 2).
3. Marcar uma decisão como aprovada/rejeitada/arquivada — usa `UpdateDecisionStatus`.

**Não-objetivos:**

- Não tocar `modules/distribution` (tipo `AssemblyDecision`, `AssemblyRepository`,
  `MockAssemblyRepository`) — permanece desconectado deste trabalho; candidato a `GOV-02`.
- Não implementar um fluxo de votação online (coletar voto de cada membro pela tela). O escopo é
  **registro e consulta da ata** de uma decisão já tomada presencialmente — consistente com o
  anti-padrão da skill "digitalização colonizadora" (não substituir o espaço de diálogo real).
- Não criar controle de acesso por papel (coordenador vs. membro comum) para quem pode
  registrar/aprovar uma decisão. O sistema inteiro hoje autentica por **entidade**, não por
  membro individual (`AuthHandler.GetCurrentEntity`/`GetCurrentUserType` — não há sessão por
  pessoa); inventar essa granularidade aqui seria uma exceção isolada e inconsistente com todo o
  resto do produto (ex.: `cash_handler` também não distingue quem lançou). Fica para uma tarefa
  própria, maior, se o produto decidir que vale a pena — não é um `BLOQUEIO` deste contrato, é um
  limite conhecido e documentado.
- Não adicionar campo de "data real da assembleia" distinta da data de registro no sistema —
  `RecordDecision` hoje não aceita esse parâmetro e `domain.Decision.DecisionDate` fica `nil`;
  mudar a assinatura do serviço para isso é ampliação de escopo. Para este contrato, a data
  exibida é `CreatedAt` (quando a ata foi registrada no sistema), com essa simplificação citada
  explicitamente na tela (ex.: "registrada em {{.CreatedAt}}") para não implicar precisão que não
  existe.
- Não escrever teste novo para código de `core_lume` que já existe e não será alterado por este
  contrato além do necessário para a listagem (ver seção 2) — mas o que for tocado ganha teste
  (regra 10), já que esse código nunca rodou em produção e passa a ser carga real a partir de
  agora.
- Não tratar mais de um item do backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — `governance.Service` não ter
  método de listagem (`FindByEntity` só existe no repositório, não exposto pelo serviço/API
  pública) exige adicionar um método novo em 2 arquivos de `core_lume` (`decision_service.go`,
  `governance.go`). É alteração de produção pré-existente, pequena e aditiva (novo método, nada
  removido/alterado), autorizada explicitamente na seção 2 — não é desvio, é o único jeito de
  cumprir o objetivo sem duplicar a query de listagem dentro de `ui_web` (o que violaria Clean
  Architecture, regra 4 — `ui_web` não deve ter SQL direto).
- *Navalha de Occam:* reusar exatamente a estrutura que `help_handler.go`/`cash_handler.go` já
  usam (um service no construtor, `BaseHandler.RenderTemplate`, template `*_simple.html`); não
  inventar um módulo `governance` dentro de `ui_web` nem duplicar o domínio — consumir o que já
  existe em `core_lume`.

## 2. Arquivos prováveis de alteração

**Pode criar:**

- `modules/ui_web/internal/handler/governance_handler.go` — novo handler, `GovernanceHandler`,
  seguindo o padrão de `CashHandler`/`HelpHandler`.
- `modules/ui_web/internal/handler/governance_handler_test.go` — testes do handler novo.
- `modules/ui_web/templates/governance_simple.html` — formulário de registro + lista de decisões
  com status.
- `modules/core_lume/internal/service/decision_service_test.go` — teste novo para
  `DecisionService` (hoje sem nenhum teste, e este contrato o torna alcançável em produção pela
  primeira vez; regra 10).
- `modules/core_lume/pkg/governance/governance_test.go` — idem, para o pacote público.

**Pode alterar (autorização nominal, motivo: único jeito de expor listagem sem SQL direto em
`ui_web`, violando regra 4):**

- `modules/core_lume/internal/service/decision_service.go` — adicionar método
  `ListDecisions(entityID string) ([]domain.Decision, error)`, encapsulando
  `decisionRepo.FindByEntity(entityID)` (já existe na interface — nenhuma query nova no
  repositório).
- `modules/core_lume/pkg/governance/governance.go` — adicionar método `Service.ListDecisions`
  correspondente (mesmo padrão de `RecordDecision`/`GetDecisionByHash`), convertendo
  `[]domain.Decision` para `[]DecisionRecord` (tipo já exportado pelo pacote).
- `modules/ui_web/main.go` — registrar `governanceHandler.RegisterRoutes(mux)`, no mesmo padrão
  opcional/não-fatal usado para `helpHandler` (log de aviso, não `panic`, se a criação falhar).
- `modules/ui_web/go.mod` — `core_lume` já é dependência indireta (`// indirect`); importar
  `core_lume/pkg/governance` diretamente só promove a linha existente via `go mod tidy`, não
  adiciona módulo novo ao workspace.
- Um subconjunto dos templates com `<nav>` compartilhado (`dashboard_simple.html`,
  `cash_simple.html`, `members_simple.html`, `pdv_simple.html`, `supply_dashboard_simple.html`,
  `supply_stock_simple.html`, `legal_dossier_simple.html`) — adicionar o link para a nova página,
  conforme `REGRAS_PROJETO.md` seção 4 ("novo template entra na navegação de todos os
  `*_simple.html` relevantes").

**Somente leitura:** `modules/distribution/**` (todo o módulo); `modules/core_lume/internal/
domain/entities.go`, `modules/core_lume/internal/repository/interfaces.go` e `sqlite.go` (a
interface e a implementação SQLite já cobrem o necessário — `FindByEntity` já existe, nenhuma
mudança de schema ou de repositório); `.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`.

**Dependências novas autorizadas:** nenhuma dependência externa. Import interno novo:
`ui_web` → `core_lume/pkg/governance` (módulo já presente no workspace, `go.work`).

**Baseline:** `main` em `f4b9bc4` (após merge de `ING-00`/`ING-01`/`ING-02`). `governance.Service`
e toda a cadeia abaixo dele existem no código, sem nenhuma referência em `ui_web` nem teste.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 2** (soberania de dados): `SQLiteDecisionRepository` já usa `LifecycleManager` por
  entidade — nada muda aqui, só se confirma que o novo caminho de leitura/escrita respeita isso.
- **Regra 4** (Clean Architecture + DDD): `ui_web/internal/handler` não pode ter SQL direto — é
  exatamente por isso que a listagem precisa de um método novo em `core_lume`, não de uma query
  direta dentro do handler.
- **Regra 5** (pedagogia social, RF-30): a tela nova usa linguagem do domínio solidário ("Decisão
  de assembleia", "Ata"), nunca jargão técnico tipo "Decision Record"/"Hash". Se o conceito de
  hash de conteúdo (`ContentHash`) for exposto na UI, explicar em linguagem simples (ex.: "código
  de verificação", com um "?" linkado a um tópico de ajuda novo, se fizer sentido — avaliar no
  momento da execução; não é bloqueante).
- **Regra 8** (Clean Code/SOLID sem abstração especulativa): não criar interface nova para
  `GovernanceHandler` com uma única implementação; não generalizar `ListDecisions` para aceitar
  filtros que ninguém pediu.
- **Regra 9** (lint verificável): `golangci-lint run --new-from-rev=origin/main` roda sobre todo
  arquivo novo/alterado.
- **Regra 10** (cobertura proporcional ao risco): código que toca decisão de assembleia e vira
  alcançável em produção por este contrato — cobertura de teste é exigida, não opcional (ver
  seção 2, arquivos de teste novos).
- **Regra 11** (segredo: scan em todo commit): `gitleaks protect --staged -v` sem exceção.
- **Regra 14** (config/teste existente somente leitura salvo autorização nominal): nenhum teste
  existente é tocado; os arquivos de produção listados na seção 2 têm autorização nominal com
  motivo.

## 4. Semântica dos dados

- `Decision.ContentHash` é gerado por `sha256` sobre `content + entityID` (ver
  `decision_service.go`, função `generateHash`) — dá uma evidência de integridade (qualquer
  edição do conteúdo original mudaria o hash), mas **não é assinatura eletrônica qualificada**;
  não apresentar na UI como se fosse validade jurídica equivalente a isso (esse é o escopo, bem
  maior, de `CONF-02` no backlog).
- `Status` (`DRAFT`/`APPROVED`/`REJECTED`/`ARCHIVED`) reflete o resultado de uma assembleia real
  que já aconteceu fora do sistema — o sistema registra o resultado, não o produz.
- Nenhum dado pessoal sensível novo é introduzido (título/conteúdo da ata são decisão do próprio
  coletivo sobre o que registrar — mesma natureza de um documento que a entidade já produziria em
  papel).

## 5. Comandos exatos de validação

1. **Pré-validação:**
   ```bash
   git status --short
   grep -rn "governance\.\|DecisionService" modules/ui_web/ # confirma que ainda não há uso
   ```
2. **Construção e testes:**
   ```bash
   cd modules/core_lume && go build ./... && go test ./...
   cd ../ui_web && go mod tidy && go build ./... && go test ./...
   ```
3. **Efeito externo:** nenhum (rota HTTP nova, sem integração externa).
4. **Validações posteriores:** abrir PR, confirmar run real de CI (`lint`, `secret-scan`,
   `dependency-audit` verdes; `test` sem falha nova além das já conhecidas de `ING-01`/`ING-03`).
5. **Repetível pelo revisor:**
   ```bash
   go test ./... # em core_lume e ui_web
   golangci-lint run --new-from-rev=origin/main -c .golangci.yml ./... # nos mesmos 2 módulos
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [ ] Uma sessão autenticada da entidade consegue registrar uma nova decisão de assembleia
      (título + conteúdo) pela tela nova.
- [ ] A mesma tela lista as decisões já registradas da entidade, com status visível, usando
      `governance.Service.ListDecisions` (novo) → `DecisionService.ListDecisions` (novo) →
      `DecisionRepository.FindByEntity` (já existente, sem mudança).
- [ ] É possível marcar uma decisão como aprovada/rejeitada/arquivada pela tela, usando
      `UpdateDecisionStatus` (já existente).
- [ ] `modules/distribution` não foi tocado.
- [ ] O link para a nova tela aparece na navegação dos templates `*_simple.html` com `<nav>`
      compartilhado.
- [ ] `go test ./...` em `core_lume` e `ui_web` não apresenta falha nova além das já conhecidas
      (`ING-01`/`ING-03`).
- [ ] `golangci-lint run --new-from-rev=origin/main` nos 2 módulos — 0 achados novos.
- [ ] `gitleaks protect --staged -v` — sem achado.
- [ ] Nenhuma dependência externa nova; `core_lume` passa de indireta a direta em
      `ui_web/go.mod`, sem mudar o workspace.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: `go mod tidy` tentar alterar a versão de algum módulo além de
promover `core_lume` de indireto a direto (sinal de incompatibilidade inesperada); ou se
`UpdateDecisionStatus`/`RecordDecision` exigirem mudança de assinatura para funcionar na UI (o
pré-mortem da seção 1 previu só a adição de `ListDecisions` — qualquer mudança além dessa é sinal
de que a investigação desta tarefa estava incompleta). Diante de achado de que `distribution`
precisa ser tocado para a tela funcionar, parar e registrar como `BLOQUEIO` — é exatamente o
cenário que a seção 1 já isolou como fora de escopo (`GOV-02`).

## 8. Evidência necessária antes do commit

- Diff de todos os arquivos (novos e alterados).
- Saída de `go test ./...` (antes e depois) em `core_lume` e `ui_web`.
- Confirmação de que `modules/distribution` não aparece no diff.
- Captura ou link mostrando a tela nova funcionando (registro + listagem + mudança de status)
  contra uma entidade de teste real.
- Link do run de CI real confirmando os checks obrigatórios.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

_(em branco — preencher após execução e revisão a frio)_
