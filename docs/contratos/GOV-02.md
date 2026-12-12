# Contrato Executável de Tarefa — GOV-02

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `GOV-02` — Unificar o tipo de decisão duplicado de `distribution`
com o `governance.Service` real (`GOV-01`), e remover o duplicado morto `cadsol.go`.

**Status do contrato:** `aprovado` — as 3 decisões de arquitetura que bloqueavam este item
foram tomadas pelo usuário em 12/12/2026: (1) Caminho B — `distribution` passa a consumir
`governance.Service` diretamente, eliminando `AssemblyDecision` como tipo paralelo; (2)
persistência real do módulo `distribution` inteiro (`Distribution`/`DistributionMember`/
`LedgerEntry`, hoje 100% em memória) fica **fora** deste contrato, em item de backlog próprio
(`ING-11`, registrado separadamente); (3) `modules/core_lume/internal/governance/cadsol.go`
(implementação morta, zero referências) é apagado.

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md`, seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/GOV-02.md \
  "Execute exatamente o contrato anexado (GOV-02). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão dos
contratos anteriores.

**Contexto mínimo necessário:** este contrato; `modules/core_lume/pkg/governance/governance.go`
(API pública real); `modules/core_lume/internal/repository/interfaces.go` e `sqlite.go` (métodos
`FindByHash`/`UpdateStatus`/`FindByEntity` do `SQLiteDecisionRepository`, para espelhar o novo
`FindByID`); `modules/core_lume/internal/domain/entities.go` (struct `Decision` — note que
`Content` nunca é persistido, só `ContentHash`: `Save()` em `sqlite.go` não grava a coluna
`content`); `modules/distribution/internal/domain/entities.go` (struct/interface
`AssemblyDecision`/`AssemblyRepository`); `modules/distribution/internal/repository/mock.go`
(`MockAssemblyRepository`); `modules/distribution/internal/service/distribution_service.go`
(uso real de `assemblyRepo.FindByID` — só o campo `.Status` é lido, nenhum outro); `modules/
distribution/pkg/distribution/api.go` (constrói hoje os mocks internamente); `modules/ui_web/
internal/handler/governance_handler.go` (convenção já usada no projeto: `governance.NewService(lm)`
construído dentro do construtor do consumidor, recebendo só `lm`, nunca um `entityID` fixo —
porque os métodos de `governance.Service` recebem `entityID` por chamada).

**Achado que fundamenta este contrato (investigação já feita, não repetir):**
- `modules/distribution`'s `AssemblyDecision`/`AssemblyRepository` é um tipo paralelo,
  só-em-memória, que duplica conceitualmente o `governance.Decision`/`governance.Service` real
  (persistido em SQLite desde `GOV-01`). `grep` confirma zero chamadores de
  `distribution.NewDistributionService` em todo o repositório — a mudança de assinatura
  pública deste contrato não quebra nada hoje.
- `distribution_service.go` (`ApproveWithDecision`) só lê `decision.Status` do resultado de
  `assemblyRepo.FindByID` — nenhum teste ou código de produção lê `.Title`, `.Content` ou
  `.DecisionDate`. Isso importa porque `governance.Service` nunca armazena `Content` (só o
  hash) e hoje zera `DecisionDate` nos dois métodos públicos existentes (`GetDecisionByHash`,
  `ListDecisions` — ambos retornam `DecisionDate: time.Time{}` fixo). Esse é um limite
  pré-existente de `governance.Service`, fora do escopo deste contrato; o novo adaptador herda
  o mesmo limite (documentado na seção 4), sem tentar corrigi-lo.
- `AssemblyRepository.IsApproved(ctx, id) bool` está na interface e implementado no mock, mas
  **zero chamadores** em todo o módulo (nem produção, nem teste) — superfície morta na mesma
  interface que este contrato já está tocando. Removê-la aqui evita escrever uma terceira
  implementação não exercitada; não é ampliação de escopo, é Navalha de Occam sobre a própria
  interface do item.
- `modules/core_lume/internal/governance/cadsol.go` é um terceiro tipo de decisão
  (`CADSOLService`/`DecisionRecord` próprios), num pacote Go diferente (`internal/governance/`)
  do pacote real (`internal/service` + `pkg/governance`) — por isso os nomes duplicados nunca
  deram erro de compilação. `grep -rln "CADSOLService\|cadsol\." modules --include="*.go" | grep
  -v "cadsol.go$"` retorna vazio: código morto confirmado, sem nenhum uso.

**Objetivo único e verificável:**

- Adicionar `FindByID(entityID string, id int64) (*domain.Decision, error)` à interface
  `DecisionRepository` (`modules/core_lume/internal/repository/interfaces.go`), implementá-lo em
  `SQLiteDecisionRepository` (espelhando `FindByHash` — mesmas colunas, troca só o `WHERE`) e no
  fake de teste `fakeDecisionRepository` (`decision_service_test.go`); expor
  `DecisionService.GetDecisionByID` e, por fim, `governance.Service.GetDecisionByID(entityID
  string, id int64) (*DecisionRecord, error)` na API pública — espelhando exatamente
  `GetDecisionByHash`.
- Criar `modules/distribution/internal/repository/governance_assembly_repository.go`: uma
  implementação real de `domain.AssemblyRepository`, que depende de uma interface local mínima
  (não do `*governance.Service` concreto, para ficar testável com um fake, sem SQLite real):
  ```go
  type AssemblyDecisionLookup interface {
      GetDecisionByID(entityID string, id int64) (*governance.DecisionRecord, error)
  }
  type GovernanceAssemblyRepository struct {
      lookup   AssemblyDecisionLookup
      entityID string
  }
  func NewGovernanceAssemblyRepository(lookup AssemblyDecisionLookup, entityID string) *GovernanceAssemblyRepository
  ```
  `FindByID` traduz `*governance.DecisionRecord` → `*domain.AssemblyDecision` (`Title` mapeado
  direto; `EntityID` = o `entityID` capturado na construção; `Content` = `""`, com comentário
  explicando por que — `governance.Service` nunca guarda o texto completo, só o hash;
  `DecisionDate` = o valor vindo de `DecisionRecord.DecisionDate`, que hoje é sempre zero —
  comentário citando a limitação herdada). `*governance.Service` (de `pkg/governance`) satisfaz
  `AssemblyDecisionLookup` naturalmente (Go, tipagem implícita) — não precisa de adaptador
  extra para isso.
- Remover `IsApproved` de `domain.AssemblyRepository` (interface) e de
  `MockAssemblyRepository` (implementação) — não entra no novo `GovernanceAssemblyRepository`.
- Alterar `modules/distribution/pkg/distribution/api.go`: `NewDistributionService` passa a
  receber `lm lifecycle.LifecycleManager` e `entityID string`, além do `calculator` já existente;
  constrói `governance.NewService(lm)` e `repository.NewGovernanceAssemblyRepository(...)`
  internamente, e passa isso para `service.NewDistributionService(distRepo, assemblyRepo,
  calculator)` — `distRepo` continua `repository.NewMockDistributionRepository()`, sem
  alteração (persistência completa do módulo é `ING-11`, fora deste contrato). Import novo:
  `github.com/providentia/digna/core_lume/pkg/governance` e
  `github.com/providentia/digna/lifecycle/pkg/lifecycle` em `modules/distribution` — ambos já
  listados em `require`/`replace` no `go.mod` do módulo (confirmado antes deste contrato:
  nenhuma dependência nova).
- Apagar `modules/core_lume/internal/governance/cadsol.go` por inteiro.

**Não-objetivos:**

- Persistir `Distribution`/`DistributionMember`/`LedgerEntry` em SQLite — isso é `ING-11`,
  contrato próprio.
- Conectar `distribution` a `ui_web` (criar handler/rota/template) — nenhum chamador existe
  hoje para este módulo; conectá-lo à UI é tarefa futura, fora deste contrato.
- Corrigir o `DecisionDate` sempre-zerado em `governance.Service` — limitação pré-existente,
  documentada e herdada (seção 4), não corrigida aqui.
- Alterar `REGRAS_PROJETO.md` nem o formato deste template.
- Tratar mais de um item de backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* a causa mais provável de falha é a assinatura nova de `NewDistributionService`
  quebrar algum chamador que o `grep` não encontrou (ex.: gerado dinamicamente, ou um teste de
  outro módulo). Mitigação: a seção 5 roda `go build ./...` na raiz do workspace inteiro (todos
  os módulos via `go.work`), não só em `distribution` — qualquer quebra em outro módulo aparece
  no build antes do commit.
- *Navalha de Occam:* a alternativa mais simples seria só apagar `cadsol.go` e deixar a
  duplicação de `AssemblyDecision` como estava, registrando-a como dívida eterna. Rejeitada
  porque o usuário já decidiu explicitamente pelo Caminho B (consumir `governance.Service`
  real) — não é uma escolha do planejador, é uma decisão já tomada que este contrato só
  executa. Dentro do Caminho B, a versão mínima é exatamente a descrita acima: uma interface de
  1 método (`AssemblyDecisionLookup`), não um adaptador genérico para toda a API de governança.

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar ou alterar:**

- `modules/core_lume/internal/repository/interfaces.go` — adicionar `FindByID` à interface
  `DecisionRepository`.
- `modules/core_lume/internal/repository/sqlite.go` — implementar
  `SQLiteDecisionRepository.FindByID`.
- `modules/core_lume/internal/repository/sqlite_decision_test.go` — teste do novo `FindByID`
  (casos: encontrado, não encontrado, entidade errada).
- `modules/core_lume/internal/service/decision_service.go` — adicionar `GetDecisionByID`.
- `modules/core_lume/internal/service/decision_service_test.go` — adicionar `FindByID` ao
  `fakeDecisionRepository` (para satisfazer a interface) e teste de `GetDecisionByID`.
- `modules/core_lume/pkg/governance/governance.go` — adicionar `GetDecisionByID`.
- `modules/core_lume/pkg/governance/governance_test.go` (criar se não existir, ou adicionar ao
  arquivo de teste existente do pacote) — teste do novo método público.
- `modules/distribution/internal/domain/entities.go` — remover `IsApproved` da interface
  `AssemblyRepository`.
- `modules/distribution/internal/repository/mock.go` — remover
  `MockAssemblyRepository.IsApproved`.
- `modules/distribution/internal/repository/governance_assembly_repository.go` (novo) —
  implementação real.
- `modules/distribution/internal/repository/governance_assembly_repository_test.go` (novo) —
  testes unitários com um fake de `AssemblyDecisionLookup` (sem SQLite real).
- `modules/distribution/pkg/distribution/api.go` — nova assinatura de
  `NewDistributionService`.
- `modules/distribution/distribution_test.go` — ajustar a chamada de
  `NewDistributionService`/`NewMockAssemblyRepository`, se o teste de nível de pacote raiz
  construir o serviço público (confirmar lendo o arquivo antes de editar; se o teste já
  constrói via `service.NewDistributionServiceWithCalculator` diretamente com o mock — como o
  `grep` desta investigação sugere — este arquivo pode não precisar de nenhuma mudança).

**Remoção:**

- `modules/core_lume/internal/governance/cadsol.go` — apagar o arquivo inteiro (único arquivo
  do diretório `modules/core_lume/internal/governance/`; o diretório fica vazio depois, o que é
  esperado e correto em Go).

**Arquivos e diretórios somente de leitura:**

- `modules/core_lume/internal/service/decision_service.go` (métodos existentes, exceto o novo
  método a adicionar) — não alterar `RecordDecision`/`UpdateDecisionStatus`/`ListDecisions`.
- `modules/distribution/internal/service/distribution_service.go` — não precisa de nenhuma
  mudança (já recebe `AssemblyRepository` por injeção de dependência no construtor); se o
  executor achar necessário alterá-lo, isso é sinal de que o design do adaptador está errado —
  parar e reportar **BLOQUEIO**, não ajustar esse arquivo para compensar.
- `modules/ui_web/**` — este contrato não conecta `distribution` à UI; nenhum arquivo de
  `ui_web` deve ser tocado.

**Configuração de qualidade/segurança e testes existentes — somente leitura, salvo autorização
nominal:** nenhuma autorização nesta tarefa.

**Dependências novas autorizadas nesta tarefa:** nenhuma — `core_lume` e `lifecycle` já estão
em `require`/`replace` no `go.mod` de `distribution` (confirmado por leitura antes deste
contrato).

**Baseline de cobertura (medida antes deste contrato):**

- `core_lume/internal/service`: 60,1% (`go test ./internal/service/... -cover`).
- `core_lume/internal/repository`: 39,9% (`go test ./internal/repository/... -cover`).
- `distribution` (agregado real, via `go test ./... -coverpkg=./... -cover`, já que
  `internal/repository`/`internal/service`/`pkg/distribution` não têm teste próprio e só são
  exercitados pelo teste de pacote raiz): **74,0%**.
- Limiar do projeto (`REGRAS_PROJETO.md`, seção 2): 80% geral. `distribution` já está abaixo
  disso **antes** deste contrato — dívida pré-existente, fora de escopo para fechar por
  completo aqui (fechar via `ING-11`, que vai dar persistência real ao módulo inteiro). Este
  contrato só exige: nenhuma regressão frente aos números acima, e cobertura real (não
  decorativa) do código novo (`governance_assembly_repository.go`, `GetDecisionByID` nos 3
  níveis).

**Baseline de execução do workspace:**

- Branch criada a partir de `origin/main` no commit `5e6aaee` (mesmo commit onde `CRED-05`
  também foi ramificado) — `CRED-05` está em revisão em paralelo, neste momento, em outro PR;
  este contrato não depende dele e pode ser rebaseado sem conflito quando chegar a hora do
  merge, já que os conjuntos de arquivos não se tocam.
- Nenhuma alteração pré-existente do usuário no worktree desta tarefa.

## 3. Regras do projeto que precisam ser preservadas

- **Clean Code / SOLID (`REGRAS_PROJETO.md`, seção 3):** a interface
  `AssemblyDecisionLookup` de 1 método é Inversão de Dependência mínima — `distribution` depende
  só do que precisa de `governance`, não do tipo concreto `*governance.Service` nem de toda a
  sua API. Remover `IsApproved` (não usado) é Single Responsibility/Occam sobre a própria
  interface tocada, não escopo novo.
- **Gates de qualidade (`ING-00`, já concluído) aplicam-se a todo código novo/alterado deste
  contrato:** lint, cobertura sem regressão, `govulncheck`, `gitleaks` — seção 5/6 abaixo.
- **Dependência nomeada (`REGRAS_PROJETO.md`, seção 3):** nenhuma dependência nova; os imports
  novos (`core_lume/pkg/governance`, `lifecycle/pkg/lifecycle` em `distribution`) usam módulos
  já presentes no `go.mod`, não pacotes externos novos.
- **Integridade dos gates:** nenhum teste existente é removido, pulado ou enfraquecido. Remover
  `IsApproved` da interface remove também o(s) teste(s) que só testam esse método morto, se
  existir algum — não é "enfraquecer teste", é remover teste de código que deixou de existir.

## 4. Semântica dos dados e limites metodológicos

- **Fonte:** nenhum dado externo novo — esta tarefa é refatoração arquitetural interna
  (unificação de dois tipos de decisão já existentes no próprio código).
- **Campos, cálculos e limites:**
  - `AssemblyDecision.Content` será sempre `""` depois desta tarefa, para decisões obtidas via
    `GovernanceAssemblyRepository` — `governance.Service` nunca persiste o texto completo da
    decisão, só `ContentHash` (ver `RecordDecision` em `decision_service.go`: `content` é usado
    só para calcular o hash, nunca gravado). Isso é aceitável porque nenhum código de produção
    em `distribution` lê `.Content` hoje (confirmado por `grep` antes deste contrato) — mas deve
    ficar documentado em comentário no código do adaptador, não silenciado.
  - `AssemblyDecision.DecisionDate` também virá sempre zerado (`time.Time{}`) através deste
    caminho, porque `governance.Service.GetDecisionByHash`/`ListDecisions` já zeram esse campo
    hoje (limitação pré-existente, fora de escopo). `GetDecisionByID` (novo, deste contrato)
    deve herdar o mesmo comportamento por consistência com os outros dois métodos públicos do
    pacote — não deve ser o único método a "corrigir" isso sozinho, criando inconsistência
    dentro do próprio `governance.Service`.
- **Lacunas que esta entrega não resolve:** persistência completa de `Distribution` (`ING-11`);
  `DecisionDate` sempre zerado em `governance.Service` (pré-existente); `distribution` ainda não
  tem nenhum consumidor em `ui_web` (fora de escopo).

## 5. Comandos exatos de validação

1. **Pré-validações somente leitura:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git status --short
   grep -rln "CADSOLService\|cadsol\." modules --include="*.go" | grep -v "cadsol.go$"   # deve dar vazio
   grep -rn "IsApproved" modules/distribution --include="*.go"   # confirma os 2 pontos a remover
   ```
2. **Construção e testes do artefato:**
   ```bash
   cd modules/core_lume
   go build ./...
   go test ./internal/service/... ./internal/repository/... ./pkg/governance/... -cover -v
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   GOTOOLCHAIN=go1.26.12 go run golang.org/x/vuln/cmd/govulncheck@latest ./...

   cd ../distribution
   go build ./...
   go test ./... -coverpkg=./... -cover -v
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   GOTOOLCHAIN=go1.26.12 go run golang.org/x/vuln/cmd/govulncheck@latest ./...

   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   go build ./...   # build do workspace inteiro via go.work — detecta qualquer chamador quebrado em outro módulo
   ```
3. **Operações com efeito externo:** nenhuma.
4. **Validações posteriores (seguras para o revisor repetir):**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   go vet ./modules/core_lume/... ./modules/distribution/...
   ls modules/core_lume/internal/governance/   # deve dar "No such file or directory" (diretório some com o arquivo)
   ```
5. **Scan de segredo, imediatamente antes do commit:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git add modules/core_lume modules/distribution
   gitleaks protect --staged -v
   ```

## 6. Critérios objetivos de aceitação

- [ ] `governance.Service.GetDecisionByID` existe, testado, espelha `GetDecisionByHash`
      (inclusive o mesmo `DecisionDate: time.Time{}` zerado, por consistência documentada).
- [ ] `modules/distribution` não define mais `AssemblyDecision`/`AssemblyRepository` como tipo
      paralelo não-persistido de forma opaca — `GovernanceAssemblyRepository` é a implementação
      real usada por `NewDistributionService`, e `MockDistributionRepository`/
      `MockAssemblyRepository` continuam existindo só para os testes unitários de
      `distribution_service.go` (injeção explícita, não escondida).
- [ ] `IsApproved` não existe mais em `domain.AssemblyRepository` nem em nenhuma implementação.
- [ ] `modules/core_lume/internal/governance/cadsol.go` não existe mais; o diretório
      `modules/core_lume/internal/governance/` não existe mais.
- [ ] `go build ./...` na raiz do workspace (via `go.work`) termina com sucesso — nenhum módulo
      quebrado pela mudança de assinatura de `NewDistributionService`.
- [ ] Todos os comandos da seção 5 terminaram com sucesso.
- [ ] Somente os arquivos autorizados na seção 2 foram alterados (mais a remoção listada).
- [ ] As lacunas da seção 4 permanecem explícitas em comentário no código, não silenciadas.
- [ ] Código novo/alterado segue Clean Code e SOLID, cobertura sem regressão frente à seção 2
      (`core_lume/internal/service` ≥ 60,1%, `core_lume/internal/repository` ≥ 39,9%,
      `distribution` agregado via `-coverpkg=./...` ≥ 74,0%).
- [ ] Scan de segredo sem achado. `govulncheck` sem achado introduzido por esta tarefa.
- [ ] Nenhum teste existente removido/pulado/enfraquecido, exceto o(s) teste(s) específico(s) de
      `IsApproved` (que deixou de existir) — listar explicitamente na evidência (seção 8) qual
      teste foi removido e por quê.
- [ ] Nenhuma dependência nova adicionada.

## 7. Comportamento esperado em caso de falha

Seguir integralmente o texto do template (`TEMPLATE_CONTRATO_TAREFA.md`, seção 7) —
especificamente: se `go build ./...` na raiz revelar um chamador de
`NewDistributionService`/`AssemblyRepository`/`IsApproved` que o `grep` desta investigação não
encontrou, isso é comportamento inesperado — parar, coletar evidência (quem chama, por quê,
compatível ou não com a nova assinatura) antes de qualquer remendo, e se não couber nos arquivos
autorizados da seção 2, reportar **BLOQUEIO**.

## 8. Evidência necessária antes do commit

Seguir integralmente o texto do template (`TEMPLATE_CONTRATO_TAREFA.md`, seção 8). Adicionar
explicitamente: diff completo de `cadsol.go` sendo removido (prova de que nada mais no diff
depende dele); lista nominal de qualquer teste de `IsApproved` removido.

## 9. Parecer da revisão (preenchido depois da execução)

**Verificação do orquestrador (12/12/2026), reexecutada de forma independente:**

- `go build ./...` em `core_lume` e `distribution`: OK.
- `go test ./internal/service/... ./internal/repository/... ./pkg/governance/... -cover` em
  `core_lume`: `internal/service` 60,2% (baseline 60,1%), `internal/repository` 40,6% (baseline
  39,9%), `pkg/governance` 91,3% — todos sem regressão, confirmando exatamente os números do
  relato do executor.
- `go test ./... -coverpkg=./... -cover` em `distribution`: 78,6% agregado (baseline 74,0%) —
  melhora real, não decorativa (novo teste de integração ponta a ponta com SQLite real em
  `t.TempDir()`, exercitando `GovernanceAssemblyRepository` de fato).
- `golangci-lint --new-from-rev=origin/main` nos dois módulos: 0 issues, confirmado.
- `ls modules/core_lume/internal/governance/`: diretório não existe mais, confirmado.
- Divergência de baseline (branch em `601b258`, pós-CRED-05, não em `5e6aaee` como o texto do
  contrato registrava) é exatamente o superset sem conflito que a seção 1 já previa — aceito.

**Veredito do orquestrador: APROVADO.** Enviado para revisão a frio independente a seguir;
merge só ocorre após o parecer da revisão também constar aqui.
