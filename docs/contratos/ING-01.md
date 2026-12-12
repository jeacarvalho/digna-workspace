# Contrato Executável de Tarefa — ING-01

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`. Corrige os testes
> pré-existentes quebrados que `ING-00` descobriu (`BACKLOG.md`, item `ING-01`) — bloqueador para
> promover "testes passam" a check obrigatório da branch protegida.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-01`

**Status do contrato:** `executado` — aprovado e executado em 12/12/2026 (PR #2, branch
`fix/ing-01-testes-pre-existentes`); revisão a frio concluída (seção 9, APROVADO COM RESSALVAS);
aguardando merge.

**Executor escolhido:** esta mesma sessão interativa (Claude Code, Sonnet 5.5). Desvio
explícito da regra de menor custo (`FERRAMENTAS.md`, princípio 2) — perguntado ao usuário
diretamente ("executor local mais barato (`opencode run`)" vs. "esta sessão"), que escolheu
manter nesta sessão em vez de acionar um executor externo. Registrar o desvio, em vez de
escondê-lo, é a própria regra do método (mesmo padrão de `ING-00`).

**Quota/custo:** a preencher no momento da execução, conforme o executor escolhido.

**Comando de acionamento do executor:** a preencher no momento da execução.

**Revisor frio escolhido:** mesmo padrão de `ING-00`/`ING-02` — agente novo sem o contexto desta
sessão (subagente dedicado, ou nova conversa), rodando os comandos da seção 5 por conta própria
antes de dar parecer.

**Contexto mínimo necessário:** os 4 arquivos de teste listados na seção 2, os arquivos de
produção que eles testam (`modules/core_lume/internal/domain/help_topic.go`,
`modules/ui_web/internal/handler/{cash_handler.go,base_handler.go}`,
`modules/ui_web/internal/template/*.go`), `REGRAS_PROJETO.md` seção 2 (nota ativa sobre `ING-01`)
e regra 14 (testes existentes são somente leitura, salvo autorização nominal — dada aqui).

**Roteamento OpenRouter, quando aplicável:** não aplicável se o executor ficar nesta sessão;
revisitar se um executor via `opencode run`/API for escolhido.

**Objetivo único e verificável:**

Corrigir os 4 testes unitários que já falhavam no `main` antes de `ING-00` (nenhuma relação com
o bump de Go de `ING-02`, nem com os 5 testes E2E de Playwright — ver não-objetivos), para que
`go test ./...` passe em `modules/core_lume` e `modules/ui_web` sem exceção, permitindo depois
(fora deste contrato) promover o job `test` a check obrigatório da branch protegida:

1. `TestInitialHelpTopics` (`modules/core_lume/internal/domain/help_topic_test.go:369`) — espera
   `len(InitialHelpTopics) == 6`; o seed real (`help_topic.go:190`) tem **21** tópicos desde o
   commit `5df629f` (RF-30, Fase 2). Asserção ficou presa no número antigo de antes da Fase 2.
2. `TestMockHelpRepository_SeedTopics` (`modules/core_lume/internal/repository/help_repository_test.go:337`)
   — mesma causa: espera `len(topics) == 6` depois de `SeedTopics()`.
3. `TestHelpService_Initialize` (`modules/core_lume/internal/service/help_service_test.go:362`) —
   mesma causa: espera `len(topics) == 6` depois de `Initialize()`.
4. `TestCashPage_RendersWithoutErrors` (`modules/ui_web/internal/handler/cash_handler_test.go:12`)
   — falha com `lstat templates: no such file or directory` (500 + corpo "Failed to render
   template..."). Causa raiz confirmada por leitura: `NewBaseHandler` (`base_handler.go:21`) cria
   o `TemplateManager` com caminho relativo `"templates"` (`tmpl.NewTemplateManager("templates",
   devMode)`); esse caminho só resolve quando o processo roda com o diretório de trabalho em
   `modules/ui_web` (onde `templates/` de fato existe) — verdade em produção (binário roda da
   raiz do módulo) e falso quando `go test ./...` roda o pacote `internal/handler`, cujo diretório
   de trabalho é `modules/ui_web/internal/handler`.

**Não-objetivos:**

- Não tratar os 5 testes E2E (Playwright) que falham por driver não instalado
  (`please install the driver (v1.57.0) first`) — já registrado como fora de escopo em
  `BACKLOG.md`/`REGRAS_PROJETO.md`; é pré-requisito de ambiente, não bug de código, e exige
  decisão própria (instalar driver vs. outra estratégia de E2E).
- Não corrigir o bug de mascaramento do `make test-coverage` (`grep ... || true` engolindo o
  código de saída) — já contornado no `ci.yml` (`ING-00`) e registrado em `BACKLOG.md` como
  achado separado, candidato a `ING-01b` se alguém priorizar. Tratar os dois no mesmo contrato
  violaria a regra "um contrato, um item" sem necessidade real (são causas e correções
  independentes).
- Não alterar `InitialHelpTopics` nem qualquer dado/seed de produção — o teste está desatualizado
  frente ao dado real, não o contrário; a correção é sempre no teste, nunca no seed.
- Não promover o job `test` a check obrigatório da branch protegida — isso é decisão explícita do
  usuário, fora deste contrato (ver seção 7 de `ING-00.md`, que já prevê esse passo seguinte).
- Não alterar `.golangci.yml`, `.github/workflows/ci.yml`, nem qualquer outro gate configurado por
  `ING-00`/`ING-02`.
- Não tocar `modules/ui_web/templates/` nem qualquer template `*_simple.html`.
- Não tratar mais de um item do backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — a correção do item 4 (`cwd`) usar
  um caminho absoluto hardcoded (frágil a quem clonar o repo em outro lugar) em vez de algo
  relativo ao próprio diretório de teste. Mitigação: usar `t.Chdir` (Go ≥ 1.24, disponível aqui
  desde `go 1.26.12`) com caminho relativo ao pacote (`"../.."`, de
  `internal/handler` até `modules/ui_web`), que o próprio `testing` desfaz automaticamente ao
  fim do teste — não deixa estado global entre testes.
- *Navalha de Occam:* corrigir só a asserção (itens 1–3) ou só o `cwd` do teste (item 4); não
  mexer no código de produção (`TemplateManager`/`BaseHandler`) nem generalizar a resolução de
  caminho de template para todos os handlers — isso seria ampliar o escopo sem necessidade
  presente, e não é o que está quebrado hoje (em produção o caminho relativo funciona).

## 2. Arquivos prováveis de alteração

**Pode criar ou alterar (teste existente — autorização nominal, regra 14, motivo: as asserções
dos itens 1–3 referem-se a um número de seed desatualizado desde `5df629f`; o item 4 é falha de
ambiente de teste, não de comportamento):**

- `modules/core_lume/internal/domain/help_topic_test.go` — linha 371 (`TestInitialHelpTopics`).
- `modules/core_lume/internal/repository/help_repository_test.go` — linha 351
  (`TestMockHelpRepository_SeedTopics`).
- `modules/core_lume/internal/service/help_service_test.go` — linha 373
  (`TestHelpService_Initialize`).
- `modules/ui_web/internal/handler/cash_handler_test.go` — adicionar `t.Chdir(...)` em
  `TestCashPage_RendersWithoutErrors`.

**Somente leitura:** todo o resto de `modules/**/*.go` (nenhum código de produção é alterado por
este contrato — nem `help_topic.go`, nem `base_handler.go`, nem `template/*.go`); `.golangci.yml`,
`.github/workflows/ci.yml`, `Makefile`, `REGRAS_PROJETO.md` (fora da nota pontual descrita na
seção 8), `BACKLOG.md` (fora do próprio item `ING-01`).

**Dependências novas autorizadas:** nenhuma.

**Baseline:** `main` em `6a4fedf` (após merge de `ING-00`/`ING-02`, PR #1). `go test ./...` falha
hoje em exatamente 2 módulos: `core_lume` (3 testes) e `ui_web` (1 teste de handler + 5 E2E,
sendo os E2E fora de escopo). Nenhuma alteração de `ING-02` tocou esses testes.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 10** (cobertura proporcional ao risco — "bugfix: teste reproduz o defeito antes da
  correção"): os itens 1–3 já são esse caso — o teste existente já reproduz a desatualização;
  corrigir a asserção para refletir o estado real do seed (ou, melhor, usar `len(seed real)` em
  vez de literal, para não repetir o problema na próxima vez que o seed crescer) é a própria
  correção, não uma supressão.
- **Regra 14** (testes existentes somente leitura, salvo autorização nominal com motivo): a
  autorização e o motivo de cada um dos 4 arquivos estão na seção 2 acima. Nenhum teste é
  removido, pulado (`t.Skip`) ou enfraquecido — os 4 continuam verificando o mesmo comportamento,
  só com o valor/pré-condição corrigido.
- **Regra 8** (Clean Code/SOLID sem abstração especulativa): preferir `len(seed real)` a um novo
  literal mágico nos itens 1–3, quando isso não exigir importar nada novo nem criar abstração
  além do necessário (ver seção 6, critério de aceite).
- **Regra 9** (qualidade verificável por ferramenta): `golangci-lint run
  --new-from-rev=origin/main` roda sobre os 4 arquivos alterados antes do commit, igual a
  qualquer outra tarefa.
- **Regra 11** (segredo: scan em todo commit): `gitleaks protect --staged -v` antes do commit,
  sem exceção.

## 4. Semântica dos dados

Não aplicável — esta tarefa não lê, grava nem transforma dado de negócio/entidade; `HelpTopic` é
conteúdo educativo estático do próprio código (`InitialHelpTopics`), não dado de usuário.

## 5. Comandos exatos de validação

1. **Pré-validação:**
   ```bash
   git status --short
   cd modules/core_lume && go test ./... 2>&1 | grep -E "FAIL|ok"
   cd ../ui_web && go test ./... 2>&1 | grep -E "FAIL|ok"
   ```
2. **Construção e correção:**
   ```bash
   # Itens 1–3: corrigir o literal de contagem (ou trocar por len(domain.InitialHelpTopics))
   # Item 4: adicionar t.Chdir("../..") no início de TestCashPage_RendersWithoutErrors
   cd modules/core_lume && go build ./... && go test ./...
   cd ../ui_web && go build ./... && go test ./...
   ```
3. **Efeito externo:** nenhum.
4. **Validações posteriores:** push numa branch dedicada, PR contra `main`; confirmar no run real
   da CI que o job `test` passa (exceto os 5 E2E, que continuam fora de escopo e devem ser
   citados explicitamente no corpo do PR como conhecidos/não tratados aqui).
5. **Repetível pelo revisor:**
   ```bash
   go test ./... # em modules/core_lume e modules/ui_web
   golangci-lint run --new-from-rev=origin/main -c .golangci.yml ./... # nos mesmos 2 módulos
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `TestInitialHelpTopics`, `TestMockHelpRepository_SeedTopics` e `TestHelpService_Initialize`
      passam. Os dois últimos usam `len(domain.InitialHelpTopics)` como oráculo (não circular,
      porque `SeedTopics()`/`Initialize()` de fato iteram sobre ele); o primeiro, por testar o
      próprio pacote `domain` sem oráculo independente, usa o literal `21` documentado — exatamente
      o fallback previsto na seção 7.
- [x] `TestCashPage_RendersWithoutErrors` passa, independente do diretório de trabalho com que
      `go test` é invocado (`t.Chdir("../..")` fixa o `cwd` dentro do próprio teste, desfeito
      automaticamente pelo `testing` ao final).
- [x] `go test ./...` em `modules/core_lume` e `modules/ui_web` (e revalidado nos 14 módulos) não
      apresenta nenhuma falha nova — o grupo de testes E2E em `ui_web` (fora de escopo) continua
      exatamente como estava em `main`, nenhuma diferença introduzida por esta tarefa (ver
      caracterização corrigida na seção 8, depois da revisão a frio).
- [x] Nenhum arquivo de produção foi alterado — `git diff --stat` confirma só os 4 arquivos de
      teste + `docs/contratos/ING-01.md` + `BACKLOG.md` + a nota pontual autorizada em
      `REGRAS_PROJETO.md` (seção 2) — 7 arquivos, não 6 (contagem corrigida pela revisão a frio).
- [x] `golangci-lint run --new-from-rev=origin/main` em `core_lume` e `ui_web` — 0 achados novos.
- [x] `gitleaks protect --staged -v` — sem achado.
- [x] Nenhum teste foi removido, pulado ou enfraquecido — os 4 continuam testando exatamente o
      mesmo comportamento (contagem de tópicos após seed/inicialização; renderização sem erro da
      página de caixa), só com pré-condição/valor corrigido.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: a correção do item 4 exigir tocar código de produção (sinal de
que a causa raiz não é só o `cwd` do teste, e o pré-mortem da seção 1 estava incompleto); ou se
`len(domain.InitialHelpTopics)` não for acessível do pacote de teste sem criar import cíclico ou
exportar algo que hoje é privado (nesse caso, usar o literal `21` mesmo, documentado com
comentário apontando para `help_topic.go`, em vez de forçar uma abstração nova). Diante de
qualquer teste adicional que comece a falhar depois da correção (regressão), parar e isolar causa
antes de seguir — não "ajustar" um segundo teste de passagem para fazer o CI ficar verde.

## 8. Evidência necessária antes do commit

- **Antes** (branch `main`, `6a4fedf`): `go test ./...` falhava em 3 testes de `core_lume`
  (`TestInitialHelpTopics`, `TestMockHelpRepository_SeedTopics`, `TestHelpService_Initialize`) e
  1 de `ui_web/internal/handler` (`TestCashPage_RendersWithoutErrors`), além do grupo de testes
  E2E em `ui_web` (já conhecido, fora de escopo).
- **Depois** (branch `fix/ing-01-testes-pre-existentes`, commit `ab4524c`): `go test ./...` limpo
  em `core_lume` (3/3 pacotes `ok`) e em `ui_web/internal/handler` (`ok`); o grupo E2E em `ui_web`
  continua exatamente como estava, sem nenhuma diferença introduzida por esta tarefa.
- `git diff --stat` confirma 7 arquivos: os 4 testes corrigidos, `docs/contratos/ING-01.md`,
  `BACKLOG.md` e a nota pontual em `REGRAS_PROJETO.md` (autorizada pela seção 2) — nenhum arquivo
  de produção. **Correção pós-revisão:** a seção 6 original citava "6 arquivos"; o diff real tem
  7 — a alteração em si sempre esteve autorizada, só a contagem estava errada.
- PR real: [#2](https://github.com/jeacarvalho/digna-workspace/pull/2). Run de CI
  `48987760434`/`48988156104`: `lint` ✓, `secret-scan` ✓, `dependency-audit` ✓, `test` ✗.
  **Correção pós-revisão (achado de severidade média da revisão a frio):** a afirmação original
  aqui — "única causa da falha são os 5 `TestE2E_*` já conhecidos, por driver ausente" — estava
  imprecisa. O grupo E2E de `ui_web` tem 8 funções `TestE2E_*`, não 5: 1 `SKIP`
  (`TestE2E_Browser_Minimal`); 1 **panic real e pré-existente**, não relacionado a driver — conflito
  de registro de rota `/login` entre `e2e_rf12_accountant_link_test.go:65` e
  `internal/handler/auth_handler.go:166` —, que aborta o binário de teste do pacote e impede que
  `TestE2E_Simplificado` e `TestE2E_FluxoCompleto_Validador` sequer rodem; e só os 4 restantes
  falham de fato por driver Playwright ausente. O revisor confirmou, reproduzindo em worktree
  limpo a partir de `main` (`6a4fedf`), que esse panic já existia **antes** de `ING-01` — não é
  regressão desta tarefa. Registrado como item novo de backlog, `ING-03` (ver `BACKLOG.md`).
- Parecer da revisão a frio: seção 9 abaixo.

Depois de concluído: atualizada a ressalva de `REGRAS_PROJETO.md` seção 2 e o estado de `ING-01`
em `BACKLOG.md`. Ainda pendente, fora deste contrato: decisão do usuário sobre promover `test` a
check obrigatório da branch protegida (o grupo E2E continua sem solução — e agora sabemos que não
é só o driver, ver `ING-03` —, então promover agora
bloquearia todo PR por causa deles).

## 9. Parecer da revisão

Revisão a frio feita em 12/12/2026, por um agente novo, sem o histórico desta sessão de
execução — rodou os comandos por conta própria em dois `git worktree` temporários (um na branch
da tarefa, outro em `main`, para isolar regressão), sem depender das afirmações do contrato.

**Veredito:** APROVADO COM RESSALVAS.

**Achados:**

- **[BAIXA]** A seção 6 (critério de aceite) e a seção 8 (evidência) originais citavam "6
  arquivos" alterados; o diff real (`git diff main...fix/ing-01-testes-pre-existentes --stat`)
  tem 7 — faltava contar a nota pontual em `REGRAS_PROJETO.md`. A alteração em si sempre esteve
  autorizada pela seção 2 do próprio contrato; era só a contagem que estava errada. **Corrigido**
  nesta revisão.
- **[MÉDIA]** A seção 8 original afirmava que "a única causa da falha [no job `test`] são os 5
  `TestE2E_*` já conhecidos, por driver ausente" — impreciso. O grupo E2E de `modules/ui_web` tem
  **8** funções `TestE2E_*`, não 5: 1 `SKIP` (`TestE2E_Browser_Minimal`); 1 **panic real e
  pré-existente** — conflito de registro de rota `/login` entre
  `e2e_rf12_accountant_link_test.go:65` e `internal/handler/auth_handler.go:166` (não
  "driver ausente") — que aborta o binário de teste do pacote e impede que
  `TestE2E_Simplificado` e `TestE2E_FluxoCompleto_Validador` sequer executem; e só os 4 restantes
  falham de fato por driver Playwright ausente. O revisor confirmou, reproduzindo em worktree
  limpo a partir de `main` (`6a4fedf`), que esse panic já existia antes de `ING-01` — **não é
  regressão desta tarefa**, é um bug pré-existente que o contrato caracterizou incorretamente.
  **Corrigido** nesta revisão (texto da seção 8) e **registrado** como item novo de backlog
  (`ING-03`, ver `BACKLOG.md`), para que não se presuma, no futuro, que "só falta instalar o
  driver" para a suíte E2E passar.

**Confirmado por execução independente do revisor, sem achado de regressão:** os 4 testes-alvo
passam (`core_lume` 3/3 pacotes `ok`; `TestCashPage_RendersWithoutErrors` isolado também passa);
as correções são honestas — nenhum `t.Skip`, nenhuma asserção esvaziada; `len(domain.
InitialHelpTopics)` é um oráculo válido (não circular) em `help_repository_test.go`/
`help_service_test.go`, confirmado lendo `help_repository.go:282-297` e `help_service.go:132-142`
(ambos de fato iteram sobre `domain.InitialHelpTopics`); `t.Chdir` é seguro neste pacote (sem
`t.Parallel()` em uso); `golangci-lint` com 0 achados novos em `core_lume`/`ui_web`; `gitleaks`
sem achado; nenhum arquivo de produção alterado; branch protection de `main` inalterada
(`lint`+`secret-scan`+`dependency-audit`, sem `test`).

**Limitação da revisão:** não reexecutou `go test ./...` nos 14 módulos completos — validou em
profundidade só os 2 módulos tocados pelo diff (`core_lume`, `ui_web`), que é onde qualquer
regressão poderia aparecer.

**Os critérios de aceite da seção 6 de fato provam o objetivo da seção 1, ou só foram marcados?**
Provam, para o núcleo da tarefa — cada um foi reverificado por execução independente do revisor,
não só por leitura. A única ressalva é que a evidência que sustentava o critério "nenhuma falha
nova nos E2E" caracterizava errado a causa real (achado de severidade média acima); o critério em
si permanece verdadeiro — nenhuma falha nova foi introduzida —, só a descrição da causa estava
incompleta.

**Telemetria mínima do método:**

- Falhas de validação nesta tarefa: `1` confirmada pelo revisor — evidência da seção 8 sobre a
  causa das falhas em `ui_web` estava factualmente incorreta (contagem e natureza das falhas
  E2E).
- Escalou para ferramenta/modelo caro: `não` — revisão concluída com ferramentas locais (`go
  test`, `golangci-lint`, `gitleaks`, `gh`) e dois worktrees temporários.
- Revisor achou defeito real: **sim** — um bug real pré-existente (panic de rota `/login`
  duplicada) não descrito corretamente pelo executor, além da contagem de arquivos imprecisa na
  seção 6. Nenhum achado indica regressão, risco de segurança ou dado comprometido; o trabalho
  central da tarefa (corrigir os 4 testes) está correto e foi verificado de forma independente.
