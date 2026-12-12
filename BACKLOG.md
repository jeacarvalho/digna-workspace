# BACKLOG.md — Projeto Digna

> Migrado de `docs/06_roadmap/03_backlog.md` (v1.4, 27/03/2026) e `docs/06_roadmap/04_status.md`
> (v2.0, 27/03/2026) para o formato de épico/item de `metodo-ia-dev`, com "Estado" reapurado
> contra a evidência real do repositório (`git log`), não copiado das datas desses documentos.
> Os documentos originais ficam como histórico em `docs/06_roadmap/` — não editá-los como se
> fossem a fonte viva do backlog a partir de agora; esta é.
>
> **Convenção de prefixo:** `ING-xx` = infraestrutura/processo (gates, CI); `RF-xx` = requisito
> funcional já numerado pelo BRD/PDF v1.0 do Digna (mantido para não perder rastreabilidade com
> `docs/02_product/01_requirements.md`); `MOD-xx` = modularização técnica; `EXP-xx` = expansão sem
> número de RF ainda atribuído.

## Antes de priorizar um item novo

Pergunta obrigatória (`metodo-ia-dev`): **"isso fecha uma lacuna real da missão declarada em
`REGRAS_PROJETO.md`, seção 1, ou só adiciona detalhe a algo que já está coberto?"**

---

### Épico ING | Infraestrutura e gates de qualidade

#### ING-00 | Bootstrap dos gates de qualidade e CI

Marco: V1 | Situação: concluído e mergeado ([PR #1](https://github.com/jeacarvalho/digna-workspace/pull/1))

Objetivo: instalar e configurar lint/análise estática com limite de complexidade
(`golangci-lint`), detector de duplicação (quando o linter escolhido oferecer), scan de segredo
(`gitleaks`, já presente na estação) integrado ao fluxo de commit, auditoria de dependências
(`govulncheck`), e workflow de CI com branch protegida — nenhum existia antes no repositório.

Tarefas: ver contrato `docs/contratos/ING-00.md` (executado; seção 6 com todos os critérios
marcados, seção 9 aguardando revisor).

Critério de aceite: os quatro comandos (lint, scan de segredo, auditoria de dependência, CI em
PR) existem, estão documentados em `REGRAS_PROJETO.md` seção 2, e rodam com sucesso contra o
estado atual do repositório sem relaxar nenhum teste existente.

Estado (2026-12-12): ✅ executado em [PR #1](https://github.com/jeacarvalho/digna-workspace/pull/1)
(branch `feat/metodo-ia-dev-bootstrap-ing-00`). CI real (run `48985007715`, o mais recente do
branch): `lint` ✓, `secret-scan` ✓, `dependency-audit` ✓, `test` ✗ honesto (achados de `ING-01`,
não bloqueante). Branch `main` protegida via API do GitHub, exigindo
`lint`+`secret-scan`+`dependency-audit`. Durante a execução, dois achados reais levaram a
decisões do usuário, registradas como itens próprios: `ING-01` (9 testes pré-existentes
quebrados — 3 em `core_lume`, `TestCashPage_RendersWithoutErrors`, 5 E2E por driver Playwright
não instalado; contagem corrigida em 12/12/2026 após a revisão a frio apontar que o contrato
original citava só "4") e `ING-02` (vulnerabilidades de stdlib, resolvidas com bump de
`go1.25.4` para `go1.26.12`). Revisão a frio concluída em 12/12/2026: **APROVADO COM RESSALVAS**
(parecer completo em `docs/contratos/ING-00.md` seção 9). Achado mais relevante: o commit
`8c81b55` misturou, sem registro de evidência, as mudanças pré-staged pelo planejador com as
autorizadas por `ING-00` — a autorização em si existia (respostas do usuário antes do commit),
só não estava documentada dentro do contrato; corrigido retroativamente no próprio contrato.
**PR #1 mergeado em 12/12/2026** (commit `6a4fedf` em `main`).

Decisões pendentes: nenhuma.

Origem: regra do método (`metodo-ia-dev`, `TEMPLATE_GENESE_PROJETO.md` §4) — nenhum outro item de
código deveria ser priorizado antes dele.

#### ING-01 | Corrigir testes quebrados pré-existentes (descobertos pelo bootstrap ING-00)

Marco: V1 | Situação: concluído e mergeado ([PR #2](https://github.com/jeacarvalho/digna-workspace/pull/2))

Objetivo: corrigir os 4 testes que já falhavam no `main` antes de qualquer alteração desta
migração, descobertos ao rodar `make test-coverage` como parte da execução de `ING-00`:

1. `TestInitialHelpTopics` (`modules/core_lume/internal/domain`) — espera 6 tópicos de ajuda,
   o seed real tem 21 desde o commit `5df629f` (RF-30). Asserção ficou presa no número antigo.
2. `TestMockHelpRepository_SeedTopics` (`modules/core_lume/internal/repository`) — mesma causa.
3. `TestHelpService_Initialize` (`modules/core_lume/internal/service`) — mesma causa.
4. `TestCashPage_RendersWithoutErrors` (`modules/ui_web/internal/handler`) — falha com
   `lstat templates: no such file or directory`; `go test` roda cada pacote com o diretório do
   próprio pacote como `cwd`, e o handler carrega template com caminho relativo `"templates"` —
   falha sempre que executado assim, não é falha de ambiente.

Fora de escopo deste item (mas relacionado — avaliar separadamente se vira item próprio): testes
E2E (Playwright) falham com `please install the driver (v1.57.0) first` — pré-requisito de
ambiente (driver nunca instalado neste clone), não bug de código; resolver com
`scripts/dev/setup_test_env.sh` ou instalação direta do driver, não com mudança de teste.

**Achado adicional (mesma investigação):** o target `make test-coverage` engole o código de
saída de cada módulo (`go test ... | grep ... || true`) — a pipeline nunca falha, mesmo com teste
quebrado. Isso significa que `make test-coverage` sempre "passa" independente do resultado real;
quem confiar nele localmente para validar uma tarefa está sendo enganado. `ci.yml` já contorna
isso rodando `go test` direto, sem o Makefile, no job `test` — mas o target em si continua
quebrado para quem o usa fora da CI. Corrigir isso é parte do mesmo item (ou motivo para separar
em `ING-01b`, à critério de quem priorizar).

Critério de aceite: os 3 testes de `help_topic`/`help_repository`/`help_service` refletem o
número real de tópicos (ou usam `len(seed real)` em vez de literal, para não repetir o problema
quando o seed crescer de novo); `TestCashPage_RendersWithoutErrors` passa independente do `cwd`
em que `go test` o executa.

Estado (2026-12-12): ✅ executado em
[PR #2](https://github.com/jeacarvalho/digna-workspace/pull/2) (branch
`fix/ing-01-testes-pre-existentes`). Os 4 testes corrigidos sem tocar código de produção: 3 por
asserção de contagem (trocada pelo próprio seed real, `domain.InitialHelpTopics`, como oráculo,
onde `SeedTopics()` de fato itera sobre ele); 1 por `t.Chdir` dentro do teste, corrigindo a
dependência de `cwd`. CI real confirma: `lint` ✓, `secret-scan` ✓, `dependency-audit` ✓, `test`
ainda ✗ — pelo grupo de testes E2E em `ui_web`, explicitamente fora de escopo. Revisão a frio
concluída em 12/12/2026: **APROVADO COM RESSALVAS** (parecer completo em
`docs/contratos/ING-01.md` seção 9). Achado principal: a caracterização original desse grupo E2E
("5 testes, só driver ausente") estava imprecisa — na realidade são 8 funções `TestE2E_*`: 1
`SKIP`, 1 panic real pré-existente (rota `/login` duplicada, registrado agora como `ING-03`), e
só 4 de fato por driver ausente; confirmado pelo revisor que o panic já existia antes de `ING-01`
(reproduzido em `main`), não é regressão. **PR #2 mergeado em 12/12/2026.** Falta: decisão
separada sobre promover `test` a check obrigatório da branch protegida (o grupo E2E continua sem
solução — e não é só o driver, ver `ING-03` —, então promover agora bloquearia todo PR por causa
dele).

Origem: descoberta durante a execução de `ING-00` (metodologia "diante de comportamento
inesperado", `TEMPLATE_CONTRATO_TAREFA.md` seção 7); decisão de política registrada com o
usuário em 12/12/2026.

#### ING-02 | Atualizar toolchain Go (1.25.4 → 1.26.12) — corrige CVEs de stdlib (crypto/tls, crypto/x509, net/http)

Marco: V1 | Situação: concluído

Objetivo: eliminar vulnerabilidades reais da biblioteca padrão do Go, descobertas pelo primeiro
run do job `dependency-audit` (PR #1) — não uma dependência de terceiro, a própria stdlib
(`crypto/tls`, `crypto/x509`) na versão `go 1.25.4` fixada em `go.work` e nos 14 `go.mod`.

Estado (2026-12-12): ✅ bump em duas etapas. Primeiro `go 1.25.4` → `go 1.25.7` (resolveu as 36
vulnerabilidades originais). O run real de CI revelou que o banco de vulnerabilidades (atualizado
em 11/12/2026) já tem correções novas só disponíveis em `go1.26.9`+ — a série `1.25.x` não recebe
mais backport delas. Segunda etapa, aprovada explicitamente pelo usuário na mesma sessão:
`go 1.25.7` → `go 1.26.12`. Build e teste revalidados nas duas etapas, sem regressão (as mesmas
9 falhas pré-existentes já catalogadas em `ING-01` — contagem corrigida em 12/12/2026 pela
revisão a frio: o texto original deste item dizia "4", contando só os 3 testes de `core_lume` +
`TestCashPage_RendersWithoutErrors`, sem somar os 5 testes E2E de driver Playwright não
instalado, também pré-existentes). `dependency-audit` passa a ser check obrigatório da branch
protegida. Contrato e adendo de escopo em `docs/contratos/ING-02.md`.

Origem: descoberta durante a execução de `ING-00`; decisão do usuário em 12/12/2026 de corrigir
a causa imediatamente, em vez de só registrar o risco.

#### ING-03 | Corrigir panic de rota `/login` duplicada (conflito de registro no `ServeMux`)

Marco: V1 | Situação: concluído e mergeado ([PR #5](https://github.com/jeacarvalho/digna-workspace/pull/5), APROVADO)

Objetivo: corrigir o panic real que aborta o binário de teste do pacote `modules/ui_web` ao
rodar qualquer teste E2E que registre rotas: `panic: pattern "/login" (registered at
e2e_rf12_accountant_link_test.go:65) conflicts with pattern "/login" (registered at
internal/handler/auth_handler.go:166)`. É bug de produção/teste pré-existente — confirmado pela
revisão a frio de `ING-01` reproduzindo em worktree limpo a partir de `main` (`6a4fedf`), antes
de qualquer mudança desta migração.

Efeito concreto: o panic não é só uma falha isolada — ele aborta o processo de teste do pacote
inteiro, impedindo que `TestE2E_Simplificado` e `TestE2E_FluxoCompleto_Validador` sequer
executem (não aparecem como `FAIL`, simplesmente nunca rodam). Instalar o driver Playwright
(pré-requisito já conhecido, ver histórico de `ING-01`) não resolve isso — mesmo com o driver
presente, esse panic continuaria quebrando a suíte E2E inteira.

Critério de aceite: `go test ./...` em `modules/ui_web` não produz panic; `TestE2E_RF12_
AccountantLink` passa ou falha normalmente (sem abortar o binário); `TestE2E_Simplificado` e
`TestE2E_FluxoCompleto_Validador` chegam a executar (independente de precisarem do driver
Playwright, que é decisão separada).

Estado (2026-12-12): ✅ corrigido e mergeado. Renomeadas as 3 ocorrências do mock de teste
(`"/login"` → `"/e2e-mock-login"`); nenhum código de produção tocado. Ao corrigir este panic,
revelou um bug mais severo (`ING-06`, deadlock real em produção), tratado em contrato próprio
antes de fechar este. Revisão a frio reproduziu o panic original revertendo o fix e confirmou a
correção de forma independente — **APROVADO**.

Origem: achado da revisão a frio de `docs/contratos/ING-01.md` (seção 9), 12/12/2026.

---

#### ING-04 | `go mod tidy` falha em `ui_web` — `legal_facade` sem `require`/`replace`

Marco: V1 | Situação: concluído e mergeado ([PR #6](https://github.com/jeacarvalho/digna-workspace/pull/6), APROVADO)

Objetivo: corrigir `go mod tidy` em `modules/ui_web`, que hoje falha tentando baixar
`github.com/providentia/digna/legal_facade` da rede (repositório inexistente no GitHub — é
módulo interno do workspace, não pacote externo). Causa: `legal_handler.go` (commit `5df629f`)
importa `legal_facade/pkg/document`, mas `modules/ui_web/go.mod` nunca ganhou o `require`+
`replace` correspondente — hoje só compila porque `go.work` resolve o módulo por fora do
`go.mod`. `go build`/`go test` não são afetados (passam normalmente via `go.work`); só `go mod
tidy` (e qualquer ferramenta que dependa só do `go.mod`, fora do workspace) quebra.

Correção testada e confirmada (não aplicada — fora de autorização nominal de `GOV-01`, que
descobriu o problema): adicionar `github.com/providentia/digna/legal_facade v0.0.0` ao
`require` e `=> ../legal_facade` ao `replace` de `modules/ui_web/go.mod`, igual ao padrão já
usado para `core_lume`/`reporting` no mesmo arquivo.

Critério de aceite: `cd modules/ui_web && go mod tidy` conclui sem erro de rede; `go build ./...`
e `go test ./...` continuam passando sem mudança de comportamento.

Estado (2026-12-12): ✅ corrigido e mergeado. Adicionado o par `require`/`replace` de
`legal_facade`, mesmo padrão já usado em `modules/integration_test/go.mod`. Nenhum arquivo `.go`
alterado, nenhuma dependência externa genuína nova. Revisão a frio reverteu a correção,
reproduziu o erro original e confirmou de forma independente — **APROVADO**.

Origem: achado da execução de `docs/contratos/GOV-01.md` (seção 8), 12/12/2026.

---

#### ING-05 | Teste frágil: `TestSQLiteFiscalAdapter_LoadEntries` depende de ordem não garantida

Marco: V1 | Situação: concluído e mergeado ([PR #7](https://github.com/jeacarvalho/digna-workspace/pull/7), APROVADO)

Objetivo: corrigir `TestSQLiteFiscalAdapter_LoadEntries`
(`modules/accountant_dashboard/internal/repository`), que falha de forma intermitente na CI
(mas não localmente) porque a asserção depende da ordem de retorno das linhas de `LoadEntries`
sem `ORDER BY` explícito na query — o SQLite não garante ordem sem isso. Observado numa rodada
real de CI do PR de `GOV-01` (run `48994704682`, job `150697070559`): `Entry 1 Description =
Compra de material, want 'Venda à vista'`. Confirmado não ser regressão de `GOV-01`: módulo
inteiro ausente do diff daquele PR, teste passa 5/5 em execução local repetida, ausente das 2
rodadas de CI anteriores em `main`.

Critério de aceite: `TestSQLiteFiscalAdapter_LoadEntries` passa de forma consistente em
execuções repetidas (`go test -count=10`), sem depender de ordem implícita do SQLite.

Estado (2026-12-12): ✅ corrigido e mergeado. **Causa raiz real era diferente da hipótese
registrada acima:** a query já tinha `ORDER BY e.id, p.id` — confirmado por leitura direta do
código antes de escrever o contrato. O problema real era que o resultado era montado iterando um
`map[int64]*EntryDTO` (ordem de iteração intencionalmente randomizada pelo Go), descartando a
ordem já correta vinda do SQL. Corrigido com um slice que rastreia a ordem de primeira aparição
de cada `entryID`. Teste não foi tocado. Intermitência reproduzida localmente antes do fix (4-5
falhas em cada 20-30 execuções) e eliminada depois (0 falhas em 30, confirmado por este
orquestrador e pela revisão a frio, que reproduziu 150 execuções com o fix revertido: 2-4
falhas por lote de 30) — **APROVADO**.

Origem: achado da revisão a frio de `docs/contratos/GOV-01.md` (seção 9), 12/12/2026.

---

#### ING-06 | Deadlock real em `SQLiteManager.getAccountantLinkService` (self-deadlock de `RWMutex`)

Marco: V1 | Situação: novo — **severidade alta, bug de produção, não só de teste**

Objetivo: corrigir um self-deadlock real em
`modules/lifecycle/pkg/lifecycle/sqlite.go:262` (`getAccountantLinkService`). A função adquire
`m.mu.Lock()` (escrita) e, ainda com ele preso, chama `m.GetCentralConnection()`
(`sqlite.go:134`), que tenta `m.mu.RLock()` — `sync.RWMutex` do Go **não é reentrante**: uma
goroutine que já tem o lock de escrita trava para sempre ao tentar também o de leitura no mesmo
mutex. Afeta a primeira chamada de qualquer um dos 9 métodos de `AccountantLinkService`
(`CreateLink`, `DeactivateLink`, `GetEnterpriseLinks`, `GetAccountantLinks`,
`ValidateAccountantAccess`, `GetValidEnterprisesForAccountant`, etc. — todos passam por
`getAccountantLinkService()` primeiro) feita num `SQLiteManager` que ainda não abriu a conexão
central (`m.accountantLinkService == nil`); chamadas seguintes no mesmo processo não travam
(`svc` já não é `nil`, cai no caminho rápido só com `RLock`). Bug pré-existente desde o commit
`12d4716` (RF-12, 11/03/2026) — confirmado por `git blame`, não introduzido por nenhuma mudança
desta migração.

**Como foi achado:** ao corrigir `ING-03` (panic de rota `/login` duplicada), um teste que
nunca tinha chance de rodar antes (`TestRF12_Integration`, no mesmo arquivo/pacote da função que
panicava) passou a executar — e travou por 10 minutos até o timeout do próprio Go matar o
binário com `panic: test timed out after 10m0s`. Reproduzido isolado (`go test -run
TestRF12_Integration -timeout 15s`), com stack trace confirmando o self-deadlock exato em
`sync.RWMutex.RLock` dentro de `GetCentralConnection`, chamado de dentro de
`getAccountantLinkService` com o lock de escrita já preso.

**Risco real:** isto não é só um problema de teste — é o mesmo caminho de código que o handler
de produção (`AccountantLinkHandler`) usa. Se o primeiro uso real de qualquer rota de vínculo
contábil (RF-12) acontecer antes de qualquer outra chamada já ter inicializado
`accountantLinkService`, a requisição trava para sempre (sem timeout de HTTP configurado contra
isso, hoje).

Correção provável (pequena, mecânica): a função que já está com `m.mu.Lock()` preso não pode
chamar o método público `GetCentralConnection()` (que tenta `RLock()` de novo) — extrair a
lógica de "abrir ou reaproveitar a conexão central" para um helper privado que não adquire lock
nenhum (assume que o chamador já o tem), e fazer tanto `GetCentralConnection()` (que adquire o
lock) quanto `getAccountantLinkService()` (que já o tem) chamarem esse helper.

Critério de aceite: `go test -run TestRF12_Integration -timeout 15s ./...` em `modules/ui_web`
passa sem timeout; nenhum outro método de `SQLiteManager` com o mesmo padrão de "lock de escrita
+ chamada a método que tenta lock de leitura" (confirmar por leitura de todo `sqlite.go`, não só
o caso achado).

Estado (2026-12-12): ✅ corrigido e mergeado ([PR #4](https://github.com/jeacarvalho/digna-workspace/pull/4), APROVADO).
Confirmado por leitura de `sqlite.go` inteiro (413 linhas): nenhum outro método tem o mesmo
padrão — só `getAccountantLinkService` chamava um método público que readquire `m.mu`.
Correção: corpo pós-lock de `GetCentralConnection` extraído para helper privado sem lock próprio
(`openCentralConnectionLocked`), chamado por ambos os pontos. Teste novo
`TestSQLiteManager_FirstAccountantLinkCallDoesNotDeadlock` prova o roundtrip com timeout
explícito de 5s (falha em 5,00s sem o fix, passa em 0,11s com ele). Com `ING-03` e `ING-06`
ambos mergeados, `go test ./...` em `modules/ui_web` não produz mais nenhum panic/timeout —
confirmado nesta estação depois do merge.

Origem: achado da execução de `docs/contratos/ING-03.md`, 12/12/2026.

---

#### ING-07 | Teste `TestRF12_Integration/Testar_filtro_temporal` usa janela fixa de 2024 contra vínculo criado com `time.Now()`

Marco: V1 | Situação: [PR #8](https://github.com/jeacarvalho/digna-workspace/pull/8) aberto, aguardando revisão a frio e merge

Objetivo: corrigir o subteste `Testar filtro temporal` de `TestRF12_Integration`
(`modules/ui_web/e2e_rf12_accountant_link_test.go:296-332`). O subteste cria um vínculo
contábil hoje (`CreateLink`, que internamente usa `StartDate = time.Now()`, ou seja 2026) e
depois chama `GetValidEnterprisesForAccountant` consultando uma janela **fixa e hardcoded**
de `2024-01-01` a `2024-12-31` (`e2e_rf12_accountant_link_test.go:298-299`). A query do
repositório está correta — um vínculo com `start_date` em 2026 nunca pode satisfazer
`start_date <= fim_de_2024`. A expectativa do próprio teste (de que o vínculo apareceria na
lista) sempre esteve errada; nunca foi observado porque o `CreateLink` do subteste anterior,
no mesmo `TestRF12_Integration`, travava no deadlock de `ING-06` antes de chegar aqui.

Correção provável: trocar a janela fixa de 2024 por uma janela relativa a `time.Now()` (ex.
`time.Now().AddDate(-1, 0, 0)` até `time.Now().AddDate(1, 0, 0)`), igual ao padrão já usado em
outros testes do mesmo arquivo que evitam datas fixas (ex. `testEntityID` usa
`time.Now().UnixNano()` para não colidir entre execuções).

Critério de aceite: `go test -run TestRF12_Integration -v -timeout 15s ./...` em `modules/ui_web`
passa 100%, incluindo o subteste `Testar_filtro_temporal`.

Estado (2026-12-12): ✅ corrigido. Trocada a janela fixa de 2024 por `time.Now().AddDate(-1,0,0)`
até `time.Now().AddDate(1,0,0)`, exatamente como previsto. Confirmado: `TestRF12_Integration`
passa 100% numa execução isolada (`-run`). **Achado durante a execução:** `-count=5` revelou que
o subteste `Criar e listar vínculos`, dentro do mesmo `TestRF12_Integration`, falha de forma
determinística a partir da 2ª repetição (`UNIQUE constraint failed:
enterprise_accountants.enterprise_id, enterprise_accountants.accountant_id`) — causa raiz
distinta e mais profunda que a deste contrato (ver `ING-08`), fora do seu escopo (não é a janela
de data, é a tabela `enterprise_accountants` ter `UNIQUE(enterprise_id, accountant_id)`
permanente, e os IDs usados no teste — `"cafe_digna"`/`"contador_social"` — serem fixos em vez de
únicos por execução). Critério de aceite original ajustado: execução isolada 100% (atingido);
`-count=5` não é atingível sem tocar `ING-08`, deliberadamente fora de escopo deste contrato.

Origem: achado da execução de `docs/contratos/ING-06.md`, 12/12/2026.

---

#### ING-08 | `UNIQUE(enterprise_id, accountant_id)` permanente impede religar o mesmo contador depois de desativar o vínculo

Marco: V1 | Situação: novo — **possível bug de regra de negócio, não só de teste**

Objetivo: decidir e corrigir a restrição `UNIQUE(enterprise_id, accountant_id)` na tabela
`enterprise_accountants` (`modules/lifecycle/internal/repository/central_migration.go`,
migração `create_enterprise_accountants`). O comentário de `AccountantLinkService.CreateLink`
(`modules/lifecycle/internal/service/accountant_link_service.go:20-21`) diz a regra de negócio
pretendida é "uma cooperativa só pode ter 1 contador **ATIVO** por vez" — e o código de fato
desativa o vínculo ativo anterior antes de criar um novo. Mas a `UNIQUE` do banco é sobre o
**par** `(enterprise_id, accountant_id)`, não sobre "só um ativo": uma vez que um par existiu
(ativo ou não), **nunca mais** pode ser inserido de novo — mesmo depois de desativado. Ou seja,
uma cooperativa que desliga um contador e depois quer recontratar o **mesmo** contador (caso de
uso plausível e provavelmente desejável) não consegue: `CreateLink` falha com `UNIQUE constraint
failed`.

**Como foi achado:** ao rodar `TestRF12_Integration -count=5` durante a verificação de
`ING-07`, a 2ª repetição em diante falhou criando o mesmo vínculo `cafe_digna`↔`contador_social`
pela segunda vez (o teste usa IDs fixos, não únicos por execução, ao contrário de outros testes
do arquivo) — o que expôs esta restrição real do schema, não um problema do teste em si.

Correção provável (decisão de produto, não só técnica — cabe ao usuário escolher): (a) trocar a
`UNIQUE(enterprise_id, accountant_id)` por uma constraint parcial que só proíba duplicar um par
**ativo** (SQLite suporta índice único parcial: `CREATE UNIQUE INDEX ... WHERE status =
'ACTIVE'`), permitindo reativar/recriar o vínculo depois de uma desativação; ou (b) se a regra
de negócio pretendida for mesmo "esse par nunca pode se repetir", documentar isso explicitamente
e ajustar o comentário de `CreateLink` para não sugerir o contrário.

Critério de aceite: depende da decisão de produto acima — a definir no contrato.

Estado (2026-12-12): 📋 novo — descoberto durante a verificação de `docs/contratos/ING-07.md`.

Origem: achado da execução de `docs/contratos/ING-07.md`, 12/12/2026.

#### ING-09 | Instalar o driver do Playwright no runner de CI

Marco: V1 | Situação: concluído, aprovado e mesclado
([PR #16](https://github.com/jeacarvalho/digna-workspace/pull/16),
[PR #17](https://github.com/jeacarvalho/digna-workspace/pull/17))

Objetivo original: instalar o driver do Playwright (v1.57.0) no runner de CI. Invalidado: a
Microsoft descontinuou por completo o CDN usado (`*.azureedge.net` e mirrors) — **nenhuma**
versão de `playwright-go` que ainda baixe o driver desse jeito funciona, não é questão de
escolher outra versão. O executor testou as 4 versões candidatas da lista fechada do contrato
(`v0.6401.0`, `v0.6201.1`, `v0.6201.0`, `v0.6100.0`) e nenhuma resolve nem o `go get` (todas
declaram o caminho de módulo `github.com/mxschmitt/playwright-go`, incompatível com o import
atual `github.com/playwright-community/playwright-go`) — acionou BLOQUEIO corretamente, sem
alterar nada.

Investigação do orquestrador, após o BLOQUEIO: confirmado que mesmo a versão imediatamente
anterior à quebra de caminho de módulo (`v0.6000.0`, driver `1.60.0`, caminho correto) também
tem o driver 404 no CDN — o problema é o CDN inteiro, não uma versão isolada. A versão mais
recente da própria biblioteca (`v0.6401.0`, sob `github.com/mxschmitt/playwright-go`) já migrou
para um modelo de instalação diferente (via `registry.npmjs.org` + `nodejs.org/dist`, hosts
confirmados no ar) — "ajustar" exige migrar de qualquer forma, não é opcional.

**Caminho recomendado (ainda não contratado):** trocar o import para
`github.com/mxschmitt/playwright-go` em `go.mod` e nos 7 `e2e_*_test.go`, subindo para
`v0.6401.0` (ou versão próxima). Custo mecânico (import + versão), API do Playwright
historicamente estável entre versões — menor custo do que trocar de biblioteca (ex. `chromedp`,
que exigiria reescrever a automação dos 7 arquivos de teste do zero).

Critério de aceite: a definir no novo contrato — `go test ./...` em `modules/ui_web` não produz
mais o erro de driver ausente para nenhum teste `TestE2E_*`; nenhuma API do Playwright usada
nos testes quebra na nova versão (confirmar por `go build`).

**Resultado (ING-09 v2, 12/12/2026):** o caminho recomendado foi contratado e executado —
import trocado para `github.com/mxschmitt/playwright-go v0.6401.0` em `go.mod` e nos 4
`e2e_*_test.go` que de fato usam o import (não 7; número corrigido após `grep`), mais um passo
de instalação do driver adicionado ao CI. Reexecução independente dos 6 testes `TestE2E_*`
(primeiro pelo orquestrador, depois por um revisor a frio sem contexto, ambos após uma regra
de permissão da sessão resolver um bloqueio do classificador de modo automático que antes
impedia essa verificação direta): 2 passam, 4 falham por causas específicas não relacionadas a
driver (já catalogadas em `ING-10`/`ING-12`/`ING-13`), **0 ocorrências de "please install the
driver" em qualquer um** — critério de aceite do contrato integralmente confirmado por
reexecução independente, não só pelo relato do executor. Veredito da revisão a frio: APROVADO.
Nota de processo registrada no próprio contrato: o PR #16 foi mesclado antes do parecer da
revisão constar nele, violando a condição de merge que o texto mesclado registrava; o PR #17
(só documentação) corrigiu o registro em `main` para refletir a sequência real dos eventos —
nenhuma correção de código foi necessária como consequência.

Origem: achado ao investigar a falha do job `test` no PR #11 (CRED-05), 12/12/2026 — já citado
como pendência conhecida em `ING-01`.

#### ING-10 | ~9 testes de `ui_web` esperam o `entity_id` opcional (fallback antigo removido)

Marco: V1 | Situação: concluído (parcial, por achado) e enviado para revisão
([PR #14](https://github.com/jeacarvalho/digna-workspace/pull/14))

Objetivo: atualizar os testes de integração de `ui_web` que ainda chamam rotas sem `entity_id`
na query string e esperam HTTP 200 — eles datam de antes do commit `f00b296` ("Sprint 17"), que
trocou o fallback silencioso `entity_id = "cooperativa_demo"` por um erro explícito 400
"entity_id é obrigatório" (hardening correto, evita vazar dado de uma entidade demo entre
tenants). Os testes nunca foram atualizados para o novo comportamento — não é regressão de
código de produção, é teste desatualizado (mesmo padrão já corrigido em `ING-01`).

Testes afetados (confirmados por leitura do log real da CI do PR #11): `TestSystem_HandlerRoutes`,
`TestSystem_NewHandlerValidation`, `TestPricingCalculatorIntegration`, `TestSprint05_DoD`,
`TestInterface_Supply`, `TestIntegracaoUnidadesEstoque_FluxoCompleto`, `TestUnidadesEstoque_E2E`,
`TestAtualizacaoAutomaticaLista_E2E`, `TestCalculoCustoUnitario_E2E`.

**Como foi achado:** mesma investigação de `ING-09` — provavelmente invisível até agora porque,
até `ING-03` corrigir o panic de rota `/login` duplicada, o binário de teste de `ui_web` abortava
antes de chegar a esses testes.

Critério de aceite: os 9 testes acima passam a enviar `entity_id` explícito na requisição e
passam a verde; nenhuma mudança em código de produção (`internal/handler/*.go`) — a validação
400 é comportamento correto e intencional, fica como está.

**Resultado real (corrigindo o relato inicial do executor, achado pela verificação
independente do orquestrador):** 6 dos 9 testes visados foram corrigidos de verdade (grupos
`TestSystem_HandlerRoutes/PDV_page`+`/Cash_page`, `TestSystem_NewHandlerValidation`,
`TestSprint05_DoD`, `TestInterface_Supply`). Os outros 3, e mais um subteste que o relato do
executor afirmava corrigido mas não estava
(`TestPricingCalculatorIntegration/PDV_page_includes_pricing_calculator`), revelaram causas
diferentes de `entity_id` depois do 400 resolvido — registradas como achados novos abaixo
(`ING-12` a `ING-15`), nenhuma corrigida aqui por estar fora de escopo (exigiria tocar
handler/template de produção). Nenhum handler alterado; sem regressão de cobertura.

Estado (2026-12-12): 🔎 enviado para revisão a frio, aguardando veredito e aprovação de merge.

Origem: achado ao investigar a falha do job `test` no PR #11 (CRED-05), 12/12/2026.

#### ING-12 | `GetStockItemsAPI` ignora `entity_id` — sempre lista o estoque de `cooperativa_demo`

Marco: V1 | Situação: novo — não iniciado

Objetivo: `modules/ui_web/internal/handler/supply_handler.go:713` tem
`entityID := "cooperativa_demo"` hardcoded em `GetStockItemsAPI` (GET), ignorando por completo
a entidade autenticada/consultada. Mesma classe de falha que o hardening do commit `f00b296`
corrigiu nos demais handlers — ficou essa aqui. Qualquer usuário, de qualquer entidade, que
liste o estoque, vê os dados de `cooperativa_demo`.

**Avaliação de risco do usuário (12/12/2026):** publicação atual restrita à rede local, sem
exposição multi-tenant real agora — não é urgente, mas deve ser corrigido no próximo contrato
de infraestrutura/segurança, antes de qualquer publicação multiusuário.

Critério de aceite: a definir no contrato — `GetStockItemsAPI` passa a ler `entity_id` da
requisição, igual aos demais handlers do mesmo arquivo; teste de regressão cobrindo duas
entidades diferentes vendo listas diferentes.

Estado (2026-12-12): 📋 novo.

Origem: achado durante a execução de `ING-10`, confirmado pela verificação independente do
orquestrador, 12/12/2026.

#### ING-13 | Resposta de cadastro de item de estoque sem unidade; escala de `unit_cost` divergente

Marco: V1 | Situação: novo — não iniciado

Objetivo: dois achados no mesmo handler de cadastro de item de estoque
(`supply_handler.go`, em torno das linhas 905–1038), descobertos ao investigar
`TestUnidadesEstoque_E2E`/`TestCalculoCustoUnitario_E2E` em `ING-10`: (1) a resposta HTML do
cadastro não inclui a unidade do item (tabela só com nome/tipo/quantidade/custo); (2) o handler
trata `unit_cost` de entrada como reais e multiplica por 100 internamente, mas os testes (e
possivelmente outras partes do sistema) assumem a entrada já em centavos — resultando em valores
100x maiores que o esperado (ex.: "R$ 1500,00" onde se esperava "R$ 15,00"). Não investigado a
fundo qual lado (handler ou convenção do restante do sistema) está correto — isso é parte do
trabalho do contrato.

Critério de aceite: a definir no contrato — decidir e documentar a convenção correta de escala
monetária para este handler (coerente com o padrão anti-float em centavos já usado em
`eligibility`/`core_lume`), corrigir o handler ou os testes conforme a decisão, e exibir a
unidade na resposta do cadastro.

**Achado adicional, confirmado pela revisão a frio do PR #14 (12/12/2026):**
`TestUnidadesEstoque_E2E/Teste_5:_Cálculo_de_custo_total_com_unidade` é **intermitente mesmo
isolado** (3 execuções seguidas: PASS, FAIL, FAIL) — a revisão não achou relação com a escolha
do valor de teste (`test-entity` é razoável), e suspeita que a causa seja o mesmo
`entityID` hardcoded de `ING-12` interagindo com o diretório compartilhado
`../../data/entities` entre funções de teste. Investigar essa hipótese ao corrigir `ING-12`.

Estado (2026-12-12): 📋 novo.

Origem: achado durante a execução de `ING-10`, 12/12/2026.

#### ING-14 | `TestSystem_HandlerRoutes`: `/` redireciona sempre para `/login`, mesmo com `entity_id`

Marco: V1 | Situação: novo — não iniciado

Objetivo: `DashboardHandler.HomePage` (registrada em `/`) redireciona incondicionalmente para
`/login` (`http.StatusFound`), ignorando toda query string — diferente de `DashboardPage`
(registrada em `/dashboard`), que é a que exige `entity_id`. Os subtestes "Dashboard root" e
"Dashboard with entity" de `TestSystem_HandlerRoutes` falham com 404 porque o mux construído
só por esse teste nunca registra um handler de `/login`, e o cliente HTTP padrão segue o
redirect. Não é bug de `entity_id` — é uma decisão de teste (registrar um handler de login no
mux do teste, ou ajustar a expectativa do teste) que precisa ser tomada deliberadamente, não
corrigida de passagem.

Critério de aceite: a definir no contrato — decidir se o teste deve esperar 302 para `/login`,
ou se deve montar um mux mais completo com handler de login simulado.

Estado (2026-12-12): 📋 novo.

Origem: achado durante a execução de `ING-10`, 12/12/2026 (já estava fora de escopo desde a
escrita do contrato, mas sem item próprio no backlog até agora).

#### ING-15 | `PDVHandler.PDVPage` renderiza `pdv_simple.html`, sem o container da calculadora de preços

Marco: V1 | Situação: novo — não iniciado

Objetivo: `TestPricingCalculatorIntegration/PDV_page_includes_pricing_calculator` espera o
container `pricing-calculator-container` (e o gatilho HTMX `/pdv/pricing/calculate`) na página
de PDV — mas o handler real (`PDVHandler.PDVPage`, `pdv_handler.go:195`) renderiza
`templates/pdv_simple.html`, que não tem nenhuma menção a "pricing" (confirmado por `grep`).
O elemento só existe em `templates/pdv.html`, um template diferente, que não está mais no
caminho de produção. Decidir: (a) a calculadora de preços deveria estar em `pdv_simple.html` e
foi perdida num refactor de simplificação, ou (b) ela foi intencionalmente removida da UI
simplificada e o teste está testando uma versão antiga da página — cada hipótese tem uma
correção diferente (trazer o recurso de volta vs. atualizar/remover o teste).

Critério de aceite: a definir no contrato, após a decisão acima.

Estado (2026-12-12): 📋 novo.

Origem: achado durante a execução de `ING-10`, confirmado pela verificação independente do
orquestrador (corrige o relato do executor, que afirmava este subteste corrigido), 12/12/2026.

---

### Épico GOV | Governança e autogestão

> Nasce da avaliação do sistema feita com a skill `economia-solidaria-ideacao` (12/12/2026):
> teste do backlog aplicado — fecha lacuna real de transparência/autogestão já modelada no
> domínio, não decora algo que já está pronto (o backend existe; só não é alcançável por tela).

#### GOV-01 | Tela de registro e consulta de decisões de assembleia

Marco: V1 | Situação: concluído e mergeado ([PR #3](https://github.com/jeacarvalho/digna-workspace/pull/3), APROVADO COM RESSALVAS)

Objetivo: expor em `ui_web` o `governance.Service` já existente em `core_lume`
(`RecordDecision`, `UpdateDecisionStatus`, e um método novo de listagem, `ListDecisions`),
persistido em SQLite via `LifecycleManager` — hoje real, testado por nenhum teste e alcançado
por nenhuma tela. Dá à coletividade um jeito real de registrar e consultar atas de assembleia,
em vez de esse dado existir só em papel/WhatsApp.

Critério de aceite: ver `docs/contratos/GOV-01.md` seção 6.

Estado (2026-12-12): ✅ executado por OpenCode/`glm-5.3-flash` (aprovado nominalmente em
`REGRAS_PROJETO.md` seção 2 para esta fase do projeto). Achou e corrigiu, com emenda aprovada,
um bug real pré-existente em `sqlite.go` (`FindByEntity` nunca funcionou em runtime — scan de
`created_at` incompatível). Achou e **não** corrigiu (fora de autorização) um segundo bug
pré-existente em `go.mod` de `ui_web`, registrado como `ING-04`. Revisão a frio (independente,
sem contexto da execução) rodou tudo de novo: **APROVADO COM RESSALVAS** — achou uma falha nova
não catalogada na CI real do PR, alheia a este contrato (`TestSQLiteFiscalAdapter_LoadEntries`,
registrada como `ING-05`), e uma terceira implementação duplicada do conceito de decisão/ata
(`cadsol.go`, anotada em `GOV-02`). Nenhum dos dois é regressão deste contrato. Ver
`docs/contratos/GOV-01.md` seção 9 para o parecer completo.

Origem: achado da avaliação do sistema com a skill `economia-solidaria-ideacao`, 12/12/2026 —
reclassificação de `EXP-03` (ver acima).

#### GOV-02 | Unificar `distribution.AssemblyDecision` ao `governance.Decision` real

Marco: V1 | Situação: executado e aprovado na revisão a frio, enviado para merge
([PR #13](https://github.com/jeacarvalho/digna-workspace/pull/13))

Objetivo: o módulo `modules/distribution` tem seu próprio tipo `AssemblyDecision` e
`AssemblyRepository`, usado pelo fluxo de aprovação de rateio de sobras
(`Distribution.AssemblyDecisionID`, `AssemblyRepository.IsApproved`) — mas **só existe em
memória** (`MockDistributionRepository`/`MockAssemblyRepository`,
`modules/distribution/internal/repository/mock.go`, comentário do próprio arquivo: "pode ser
substituído por implementação real em SQLite"). É um conceito paralelo e desconectado do
`governance.Decision` real que `GOV-01` está expondo. Esta tarefa decide e executa um dos dois
caminhos: (a) persistir `distribution`'s em SQLite próprio, ou (b) fazer `distribution` consumir
`governance.Service` diretamente, eliminando a duplicação. Precisa de decisão de arquitetura
antes de virar contrato — não é só "copiar o padrão de `GOV-01`".

**Achado relacionado, ainda maior, descoberto na mesma investigação:** não é só
`AssemblyDecision` que é mock — **o módulo `distribution` inteiro** (`Distribution`,
`DistributionMember`, `LedgerEntry`) só existe em memória (mesmo arquivo `mock.go`), nunca em
SQLite. Isso significa que hoje, mesmo com `GOV-01` pronto, o fluxo completo de "calcular sobras
→ aprovar em assembleia → executar rateio → gerar lançamento contábil" não sobrevive a um
restart do processo. Avaliar se `GOV-02` deve cobrir isso também ou se merece um item `ING`
próprio (persistência é infraestrutura, não só governança) — decisão de quem priorizar.

**Decisões do usuário (12/12/2026), destravando este item:** (1) caminho (b) — `distribution`
passa a consumir `governance.Service` diretamente, eliminando `AssemblyDecision` como tipo
paralelo; (2) persistência completa do módulo `distribution` (achado abaixo) fica **fora** deste
contrato, em item próprio (`ING-11` — numeração ajustada para não colidir com `ING-09`/`ING-10`,
registrados na mesma sessão); (3) `cadsol.go` (achado mais abaixo) é apagado por ser código morto
confirmado.

**Segundo achado relacionado, descoberto pela revisão a frio de `GOV-01` (12/12/2026):** existe
uma *terceira* implementação paralela do mesmo conceito de decisão/ata —
`modules/core_lume/internal/governance/cadsol.go` (`CADSOLService`, com seu próprio
`DecisionStatus`/`DecisionRecord`, SQL direto contra a mesma tabela `decisions_log`). É código
morto (nenhuma referência em lugar nenhum, confirmado por `grep`), existente desde antes de
qualquer contrato desta migração — não foi criado por `GOV-01`. Quando `GOV-02` for executado,
ampliar a investigação de "unificar duplicação de decisão" para incluir esta terceira
implementação, não só `distribution.AssemblyDecision` — decidir se é para deletar (código morto
sem uso) ou se tem alguma referência histórica/planejada que justifique manter.

**Resultado:** executado conforme as 3 decisões do usuário — `FindByID`/`GetDecisionByID`
espelhando `GetDecisionByHash`; `GovernanceAssemblyRepository` real substituindo o mock;
`IsApproved` removido (código morto confirmado); `cadsol.go` apagado. Cobertura sem regressão
(melhora real em `distribution`, 74,0%→78,6%, via novo teste de integração ponta a ponta com
SQLite real). Revisão a frio independente: **APROVADO**, sem achado crítico ou importante (2
nits não bloqueantes). Ver `docs/contratos/GOV-02.md` seção 9.

Estado (2026-12-12): ✅ aprovado, aguardando aprovação de merge do usuário.

Origem: descoberto pela avaliação do sistema com a skill `economia-solidaria-ideacao`,
12/12/2026.

#### ING-11 | Persistência real do módulo `distribution` (hoje 100% em memória)

Marco: V1 | Situação: novo — não iniciado

Objetivo: dar persistência SQLite real a `Distribution`/`DistributionMember`/`LedgerEntry`
(`modules/distribution`), hoje inteiramente em memória
(`MockDistributionRepository`, `modules/distribution/internal/repository/mock.go`). Sem isso, o
fluxo completo "calcular sobras → aprovar em assembleia → executar rateio → gerar lançamento
contábil" não sobrevive a um restart do processo, mesmo depois de `GOV-02` unificar a parte de
decisão de assembleia.

Critério de aceite: a definir no contrato — decisão de arquitetura própria (schema,
`LifecycleManager`/`central.db` vs. banco dedicado do módulo, nos mesmos moldes já decididos em
`CRED-04`/`REDE-01`).

Estado (2026-12-12): 📋 novo — separado de `GOV-02` por decisão do usuário em 12/12/2026
(persistência é infraestrutura, não governança).

Origem: achado durante a investigação de `GOV-02`, destacado como item próprio em 12/12/2026.

Origem: achado da investigação de `GOV-01`, 12/12/2026.

---

### Épico CRED | Ecossistema de Crédito (Fase 3, PDF v1.0)

#### CRED-01 (RF-27) | DAS MEI — cálculo automático

Marco: Fase 3 | Situação: concluído

Objetivo: cálculo automático do DAS MEI com base no faturamento mensal, tabela de salário mínimo
versionada, alertas de vencimento.

Estado (2026-12-12): ✅ implementado no commit `5df629f` ("feat: implement RF-27, RF-19, RF-30
(Fase 1 & 2)") — domínio, repositório, serviço, handler, templates e 17 testes unitários. Os
documentos `docs/06_roadmap/03_backlog.md` e `04_status.md` ainda marcam este item como
"📋 Backlog" porque não foram atualizados após esse commit — **não confiar nesses dois arquivos
para o estado deste item**, confiar neste `BACKLOG.md`.

Origem: PDF v1.0, seção 4.1.

#### CRED-02 (RF-19) | Perfil de Elegibilidade — campos complementares

Marco: Fase 3 | Situação: concluído (Fase 1 & 2 do próprio item)

Objetivo: campos complementares de elegibilidade (CadÚnico, inadimplência, finalidade do
crédito, tipo de entidade, valor necessário) preenchidos uma única vez, reaproveitando dados já
capturados pelo ERP.

Estado (2026-12-12): ✅ Fase 1 & 2 implementadas no commit `5df629f` — domínio, repositório,
serviço, handler, template de formulário, 13 testes unitários. Mesma ressalva de desatualização
de `docs/06_roadmap/*` que o item CRED-01.

Origem: PDF v1.0, seção 9.

#### CRED-03 (RF-30) | Sistema de Ajuda Educativa Estruturada

Marco: Transversal | Situação: concluído (Fase 1 & 2 do próprio item)

Objetivo: ajuda contextual que traduz termos técnicos (CadÚnico, CNAE, DAS MEI etc.) em
linguagem popular, com botão "?" ligado a `help_topics` em `central.db`.

Estado (2026-12-12): ✅ 20 tópicos de ajuda, componente `help_tooltip.html`, integração em 9
templates com 24+ links, handlers de listagem/busca/visualização, 15 testes — implementado no
commit `5df629f`. Pendente (ver Decisões pendentes): critério pedagógico de aceite ("usuário com
5ª série entende sem ajuda externa") ainda não tem evidência de teste de usabilidade real
registrada — é uma validação qualitativa que nenhum comando automatizado cobre; se uma tarefa
futura tocar este módulo, o contrato deve declarar explicitamente essa lacuna na seção 4
("Lacunas"), não presumir que os 20 tópicos já foram validados por usuário real.

Decisões pendentes: revisão de conteúdo educativo por ITCPs/comunidade (exigida em
`docs/04_governance/governance.md`, Comitê Pedagógico) ainda não ocorreu — decisão de produto,
não técnica; registrar aqui quando resolvida.

Origem: decisão de sessão 27/03/2026 (PDF v1.0).

#### CRED-04 (RF-18) | Motor de Indicadores Econômico-Financeiros

Marco: Fase 3 | Situação: concluído (MVP: SELIC apenas) e mergeado
([PR #9](https://github.com/jeacarvalho/digna-workspace/pull/9), APROVADO)

Objetivo: coleta diária de SELIC/IPCA/CDI (BCB SGS), câmbio (BCB PTAX), Focus e indicadores
sociais (IBGE SIDRA), com cache local (`central.db`, TTL) e camada de interpretação
contextualizada. Critério de aceite: nenhum usuário preenche dado econômico manualmente.

Estado (2026-12-12): ✅ MVP concluído e mergeado. Ideação feita com a skill `economia-solidaria-ideacao`;
recorte de MVP aprovado pelo usuário: **só SELIC** (BCB SGS, série 432) nesta primeira entrega —
CDI/IPCA/câmbio/Focus/IBGE SIDRA ficam para itens futuros, quando algum consumidor concreto
precisar deles. Simplificação deliberada: "coleta diária" (job agendado) trocada por coleta sob
demanda com cache TTL de 24h — mesmo efeito prático, sem cron/scheduler novo (ver contrato,
seção 1). Cache em arquivo SQLite dedicado do módulo (`data/indicators_engine.db`), não em
`central.db` — justificativa na seção 3 do contrato. É pré-requisito explícito de `CRED-05`
(ranqueamento por custo efetivo).

Decisões pendentes: nenhuma — recorte e arquitetura já aprovados; `ING-00` já concluído, gates
de qualidade já se aplicam ao módulo novo.

Origem: PDF v1.0, seção 5.

#### CRED-05 (RF-20) | Portal de Oportunidades — MVP (3 programas)

Marco: Fase 3 | Situação: concluído (MVP: 3 programas) e mergeado
([PR #11](https://github.com/jeacarvalho/digna-workspace/pull/11), APROVADO)

Objetivo: match automático do perfil (CRED-02) contra 3 programas (Acredita no Primeiro Passo,
Pronampe, Niterói Empreendedora), ranqueamento por custo efetivo, checklist de documentos,
alertas de prazo.

Estado (2026-12-12): ✅ MVP concluído e mergeado. Módulo novo `modules/credit_portal` (isolado,
não importa nenhum outro módulo Digna) + handler/template em `ui_web` (`/opportunities`).
Catálogo dos 3 programas fundamentado em `docs/02_product/01_requirements.md` (RF-20) e pesquisa
externa (ver contrato, seção 4). Alertas de prazo ficam fora deste MVP (nenhum dos 3 programas
tem prazo rotativo conhecido) — fica sem uso real até `CRED-07` existir. Duas lacunas de dado
registradas e exibidas como texto explícito na UI (nunca inventadas): divergência de valor em
Niterói Empreendedora (R$200 mil do RF-20 vs. R$21 mil achado em pesquisa externa) e taxa do
Acredita no Primeiro Passo não encontrada em fonte confiável. Verificado de forma independente
pelo orquestrador e por revisão a frio — ambos APROVADO (parecer completo em
`docs/contratos/CRED-05.md`, seção 9).

Decisões pendentes: nenhuma — recorte e catálogo já aprovados.

Origem: PDF v1.0, seção 6.

#### CRED-06 (RF-21) | Checklist e alertas de documentos

Marco: Fase 3 | Situação: novo

Objetivo: integração com portais de certidão (PGFN, estadual, municipal), scraping do DOU,
notificações de prazo, dashboard de documentos pendentes.

Estado (2026-12-12): 📋 não iniciado. Depende de CRED-05.

Origem: PDF v1.0.

#### CRED-07 (RF-22) | Monitoramento de DOU

Marco: Fase 3 | Situação: novo

Objetivo: scraper do Diário Oficial da União, classificação automática por relevância/match,
notificação proativa.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0.

#### CRED-08 (RF-23) | Dashboard de elegibilidade

Marco: Fase 3 | Situação: novo

Objetivo: visão consolidada de programas elegíveis, status de candidatura, histórico.

Estado (2026-12-12): 📋 não iniciado. Depende de CRED-05.

Origem: PDF v1.0.

---

### Épico CONF | Adequação Estatal e Conformidade Digital (Fase 2)

#### CONF-01 (RF-14) | Blindagem Tributária — EFD-Reinf e ECF

Marco: Fase 2 | Situação: novo — **risco alto, exige planejamento com modelo de maior
capacidade** (dados fiscais, Ato Cooperativo, Lei 5.764/71 e LC 214/2025).

Objetivo: módulo `tax_compliance` para retenções via Web Service (EFD-Reinf, séries
R-2000/R-4000), expurgo de receitas de Atos Cooperativos no Bloco M da ECF, alimentação da
DCTFWeb.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0; `docs/NEXT_STEPS.md` (consultoria estratégica 13/03/2026).

#### CONF-02 (RF-15) | Integração real Gov.br e governança digital

Marco: Fase 2 | Situação: novo — risco alto (substitui mock de autenticação por fluxo real
OAuth2 + assinatura eletrônica qualificada).

Objetivo: login real via Cidadania Digital, assinatura eletrônica qualificada (Lei 14.063/2020)
para atas de assembleia, anonimização de votação (IN DREI 79/2020), ICP-Brasil.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0.

#### CONF-03 (RF-16) | Inclusão sanitária — MTSE/MAPA

Marco: Fase 2 | Situação: novo.

Objetivo: módulo `sanitary_compliance`, Memorial Técnico Sanitário automatizado (Portaria MAPA
393/2021), exportação para o SEI.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0.

#### CONF-04 (RF-17) | Integração CADSOL/SINAES automática

Marco: Fase 2 | Situação: novo.

Objetivo: substituir mocks do módulo `integrations` por Web Services reais do MTE (Decreto
12.784/2025), matrícula automática de entidades `FORMALIZED`.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0.

---

### Épico REDE | Rede de Intercooperação (Fase 4)

#### REDE-01 (RF-24) | Perfil público da entidade

Marco: Fase 4 | Situação: novo. Critério de aceite: dado sensível nunca exposto publicamente.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0, seção 7.

#### REDE-02 (RF-25) | Mural de necessidades

Marco: Fase 4 | Situação: novo.

Estado (2026-12-12): 📋 não iniciado. Depende de REDE-01 (hash anonimizado de EntityID).

Origem: PDF v1.0, seção 7.

#### REDE-03 (RF-26) | Match de oportunidades B2B

Marco: Fase 4 | Situação: novo. Depende de REDE-01 e REDE-02.

Estado (2026-12-12): 📋 não iniciado.

Origem: PDF v1.0, seção 7.

---

### Épico MOD | Modularização técnica (SRP)

> Documentado desde 13/03/2026 em `docs/NEXT_STEPS.md`; migrado aqui porque é dívida técnica real,
> não especulação — teste do backlog aplicado: fecha lacuna de SRP já identificada, não decora
> algo que já está pronto.

#### MOD-01 | Extrair módulo `member_management`

Marco: Pós-v1 | Situação: pendência a validar.

Objetivo: mover `Member` (entidade, serviço) de `core_lume` e o handler mock de `ui_web` para um
módulo dedicado `member_management`.

Estado (2026-12-12): 🟡 só documentado (passo 1 de 7 concluído em 13/03/2026); nenhum arquivo
movido ainda — confirmar contra `modules/` antes de assumir que avançou.

Origem: `docs/NEXT_STEPS.md`.

#### MOD-02 | Modularizar `reporting`

Marco: Pós-v1 | Situação: pendência a validar.

Objetivo: handlers em `ui_web`, templates, exportação PDF/CSV/Excel, relatórios por período/membro.

Estado (2026-12-12): 🟡 módulo existe com cálculo básico de sobras; resto não confirmado.

Origem: `docs/NEXT_STEPS.md`.

#### MOD-03 | Integrar `sync_engine`

Marco: Pós-v1 | Situação: pendência a validar.

Objetivo: handler em `ui_web`, integração bidirecional com outros módulos, conexão com serviço
cloud.

Estado (2026-12-12): 🟡 módulo existe isolado (troca intercooperativa, rastreamento delta);
integração de UI não confirmada.

Origem: `docs/NEXT_STEPS.md`.

---

### Épico EXP | Expansão de longo prazo (sem RF numerado ainda)

> Itens de baixo detalhamento — qualquer um destes precisa de uma sessão de planejamento própria
> (não um contrato direto) antes de virar item executável, porque a descoberta de viabilidade
> ainda não foi feita para nenhum deles.

#### EXP-01 | Múltiplas moedas sociais (BCDs)

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-02 | Estoque substantivo (sementes, animais, horas-trabalho)

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-03 | Rateio de sobras — painel de aprovação em Assembleia

Situação: **reclassificado em 12/12/2026** — não é mais hipótese não validada. A avaliação do
sistema com a skill `economia-solidaria-ideacao` encontrou que o backend real (persistido em
SQLite) já existe (`core_lume/pkg/governance`), só nunca foi exposto em tela. Virou `GOV-01`
(contrato escrito) no épico `GOV`, abaixo — mantido aqui só como registro histórico de que o
grupo já havia sentido essa necessidade antes de saber que o backend já existia.

Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-04 | Integração contábil fiscal direta (API, sem arquivo intermediário)

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-05 | Score de crédito social

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-06 | API pública restrita (OpenAPI/Swagger)

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

#### EXP-07 | App mobile nativo / relatórios PDF avulsos

Situação: hipótese ainda não validada. Origem: `docs/06_roadmap/03_backlog.md`.

---

## Funcionalidades já concluídas (Sprints 1–16) — referência, não contrato retroativo

Implementadas antes da adoção deste método; não reabrir como item de backlog só para formalizar
retroativamente. Resumo (detalhe completo em `docs/06_roadmap/03_backlog.md` e
`docs/06_roadmap/04_status.md`, e teste real em `docs/06_roadmap/05_session_log.md`):

- RF-01 a RF-13: PDV com partidas dobradas invisíveis, registro de trabalho (ITG 2002), reservas
  obrigatórias, dossiê de formalização, sincronização offline-first, intercooperação B2B, gestão
  de caixa, gestão de membros, compras/estoque, orçamento, painel do contador social (RF-11),
  exportação SPED/CSV, vínculo contábil com delegação temporal (RF-12, 95%), visão analítica do
  contador social (RF-13, 95%).
- Identidade visual "Soberania e Suor", templates cache-proof, testes E2E com Playwright.
- 311/311 testes unitários passando (estado registrado em `04_status.md` antes do commit
  `5df629f`; os 41 testes desse commit ainda não entraram nesse total agregado — recontar antes
  de citar "311/311" como número atual).
