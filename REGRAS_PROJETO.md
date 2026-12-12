# REGRAS_PROJETO.md — Projeto Digna

> Regras que **não podem ser quebradas** — citadas pelo nome/número em todo contrato de tarefa
> (`docs/contratos/`). Este arquivo substitui, como fonte de regras obrigatórias, o conteúdo
> normativo antes espalhado em `docs/05_ai/01_constitution.md` e `docs/04_governance/governance.md`
> (mantidos como referência histórica, não mais como fonte única das regras). Instanciado a partir
> de `metodo-ia-dev` na versão `1.3.0` (ver `README.md`).

## 1. Propósito do projeto

Infraestrutura contábil e de gestão para Empreendimentos de Economia Solidária (EES) —
cooperativas, associações e coletivos — mantida pela Fundação Providentia. Promove autogestão,
soberania de dados e conformidade legal (ITG 2002, Lei das Cooperativas) sem exigir conhecimento
técnico/contábil do usuário final. Evoluiu de um ERP contábil único para um ecossistema de 4
módulos (ERP, Motor de Indicadores, Portal de Oportunidades, Rede Digna) com um sistema
transversal de ajuda educativa (RF-30).

## 2. Stack e diretórios

- **Diretório raiz:** `/home/ze-eduardo/Documentos/desenv/digna-workspace`
- **Linguagem/stack:** Go (workspace multi-módulo, `go.work`), HTMX + Tailwind no front-end
  (`modules/ui_web`), Clean Architecture + DDD por módulo (`internal/domain` sem SQL/HTTP,
  `internal/service`, `internal/repository`, `internal/handler`).
- **Banco de dados:** SQLite por entidade (`data/entities/{entity_id}.db`), não versionado
  (`.gitignore`); `data/entities/central.db` só para relações inter-tenant. Acesso exclusivo via
  `LifecycleManager` — nunca `sql.Open` direto num arquivo `.db`.
- **Comandos de validação obrigatórios antes de qualquer commit** (configurados pelo contrato
  `docs/contratos/ING-00.md`, concluído em 12/12/2026):
  - Testes unitários com cobertura: `go test ./... -cover` (por módulo, ou `make test-coverage`
    na raiz). Cobertura mínima do projeto (seção 3.1 da governança anterior): 80% geral, >90% em
    handlers. **`ING-01` (concluído em 12/12/2026):** os 4 testes que já falhavam no `main` desde
    antes de `ING-00` (3 por asserção desatualizada do número de tópicos de ajuda, corrigidas
    usando `domain.InitialHelpTopics` como oráculo; 1 por dependência de `cwd` em
    `TestCashPage_RendersWithoutErrors`, corrigida com `t.Chdir` só dentro do teste) foram
    corrigidos, sem tocar código de produção — ver `docs/contratos/ING-01.md`. **Ressalva
    restante:** o grupo de testes E2E em `modules/ui_web` continua sem passar, por duas causas
    distintas (corrigida a caracterização imprecisa que a revisão a frio de `ING-01` apontou):
    4 testes por driver Playwright não instalado nesta estação (`please install the driver
    (v1.57.0) first`); 1 teste (`TestE2E_Browser_Minimal`) pulado (`SKIP`); e um **panic real e
    pré-existente** — conflito de registro de rota `/login` entre dois arquivos — que aborta o
    binário de teste e impede mais 2 testes de sequer rodar (`BACKLOG.md`, item `ING-03`;
    instalar o driver Playwright **não** resolve esse panic). A CI reporta o resultado real do
    job `test`, mas ele **ainda não
    é check obrigatório** da branch protegida — promovê-lo é decisão separada, pendente.
  - Lint/análise estática: `golangci-lint run --new-from-rev=origin/main -c .golangci.yml ./...`,
    por módulo (config na raiz: `gocyclo` min-complexity 15, `funlen` 80 linhas/60 statements,
    `dupl` threshold 150, mais o conjunto `standard` do golangci-lint v2.5.0). Só avalia
    linhas novas/alteradas em cada PR — achado em código pré-existente ao bootstrap está
    registrado, uma vez, em `docs/contratos/ING-00_baseline_lint.txt` (≈645 achados em 12/12/2026;
    não é lista de exceção, é evidência do estado real, e não bloqueia nenhum PR por si só).
  - Scan de segredo/credencial: `gitleaks protect --staged -v` antes de cada commit local;
    `gitleaks/gitleaks-action@v2` roda em todo PR na CI. Achado é sempre **BLOQUEIO**, sem exceção
    (regra 11 abaixo).
  - Auditoria de dependências: `govulncheck ./...` por módulo (`golang.org/x/vuln/cmd/govulncheck
    v1.1.4`). **Limite conhecido:** `govulncheck` não segue o auto-switch de toolchain do
    `go.work`/`go.mod` (`go 1.26.12`, desde `ING-02`) do mesmo jeito que `go build`/`go test`
    seguem — falha local com "package requires newer Go version go1.26" (mensagem atualizada em
    12/12/2026 pela revisão a frio de `ING-02`; o `go` desta estação, via `GOTOOLCHAIN=auto`, já
    é `1.26.12`, não mais `1.22.6` — o binário base da máquina não mudou, mas o toolchain em uso
    sim). Na CI (`actions/setup-go@v5`, `go-version: 1.26.12`) isso não ocorre, porque o `go` do
    runner já nasce na versão certa e `govulncheck` roda sem esse problema de carregamento. Até
    descobrir uma versão de `govulncheck` compatível com esse cenário local, rodar `govulncheck`
    aqui exige usar o binário do toolchain correto diretamente ou confiar no resultado da CI.
  - **`ING-02` (12/12/2026):** o primeiro run de `dependency-audit` encontrou 36 vulnerabilidades
    reais da biblioteca padrão do Go (`crypto/tls`, `crypto/x509`), causadas por `go.work`/
    `go.mod` fixarem `go 1.25.4`. Bump em duas etapas, as duas aprovadas explicitamente pelo
    responsável do projeto: `1.25.4` → `1.25.7` resolveu as 36 originais; o run real de CI então
    revelou achados novos (banco de vulnerabilidades atualizado em 11/12/2026) só corrigidos a
    partir de `go1.26.9` — a série `1.25.x` não recebe mais esse backport —, levando à segunda
    etapa, `1.25.7` → `go 1.26.12`. **Versão vigente do projeto: `go 1.26.12`.** Com isso,
    `dependency-audit` passa a ser check obrigatório da branch protegida desde já, junto com
    `lint` e `secret-scan` — só `test` continua fora da lista obrigatória, por causa de `ING-01`.
  - E2E: `./scripts/dev/validate_e2e.sh --basic --headless` (fluxo de 7 passos: login → estoque →
    membro → fornecedor → compra → venda PDV → saldo/horas). Mantido como parte da seção 5 dos
    contratos que tocarem fluxo de negócio ponta a ponta. **Nesta estação**, os testes E2E
    (Playwright) também falham por driver não instalado (`please install the driver (v1.57.0)
    first`) — ver `BACKLOG.md`, item `ING-01`.
  - Todos os quatro comandos (exceto E2E, que é por contrato) rodam em `.github/workflows/ci.yml`
    a cada PR contra `main`. `lint`, `secret-scan` e `dependency-audit` são checks obrigatórios
    na branch protegida; `test` roda e reporta, mas não é obrigatório até `ING-01` fechar (decisão
    registrada no contrato `ING-00`, seção 1).
  - **Exceção registrada (12/12/2026, decisão do usuário):** toda mudança de código passa por
    branch + PR + CI real antes de chegar em `main`, sem exceção. Para correção pura de
    documentação/status (ex.: uma linha de `Situação:` desatualizada em `BACKLOG.md`, sem nenhum
    código tocado), é aceitável commitar direto em `main` (o GitHub permite bypass para
    administradores do repositório mesmo com a branch protegida) — **só quando o conteúdo não é
    código** e já foi verificado por outro meio (ex.: `git log`/`gh pr view` confirmando o fato
    antes de escrever a correção). Qualquer dúvida sobre se a mudança é "só documentação" cai na
    regra geral: abrir PR.
- **Classificação de confidencialidade do repositório:** **sensível** — o sistema processa CPF/CNPJ,
  renda, CadÚnico, inadimplência e outros dados pessoais/fiscais de entidades e seus membros.
  Repositório de código é público (Apache 2.0, ver seção 4.1 da governança anterior); os **dados**
  processados em runtime são sensíveis e ficam fora do repositório (`.gitignore`), mas qualquer
  ferramenta/modelo de IA usado para planejar, executar ou revisar tarefas deste projeto deve ser
  tratado como tendo acesso a esquema e, por vezes, a dados de teste equivalentes a dados reais.
- **Provedores/planos elegíveis para este repositório:** nenhum endpoint gratuito que retenha/treine
  com os dados enviados; preferir provedores com `data_collection: deny`/ZDR quando a tarefa expuser
  schema ou dado de teste sensível.
  **Decisão registrada (12/12/2026, pelo responsável do projeto):** `OpenCode`, modelo
  `opencode-go/glm-5.3-flash`, está **aprovado** como executor para tarefas deste repositório,
  nesta fase (ver nota abaixo sobre ausência de dado real). Continua valendo: revalidar
  quota/preço efetivo por tarefa (princípio 4 de `FERRAMENTAS.md`); se a política de retenção do
  catálogo `opencode-go` mudar ou surgir dúvida concreta sobre ela, tratar como não elegível até
  reconfirmar. Outros provedores/modelos não listados aqui continuam **[A DEFINIR]**.
  **Nota datada (12/12/2026, confirmada pelo responsável do projeto):** nesta fase não há nenhuma
  entidade/EES real formalizada usando o sistema — todo dado hoje em `data/entities/` é fixture
  de desenvolvimento/teste, e os únicos dados externos usados são públicos (bases da RFB, ex.
  cadastro de CNPJ, que não é dado pessoal sob a LGPD). Isso reduz o risco imediato, mas **não
  revoga** a classificação acima nem o `[A DEFINIR]`: a classificação é sobre o que o sistema é
  desenhado para processar, não sobre o que está carregado hoje, e a regra 15 (não presumir
  retenção de provedor) continua valendo mesmo sem dado pessoal real presente. Revisar esta nota
  antes de qualquer EES real ser formalizado no sistema.

## 3. Regras metodológicas (numeradas — citar pelo número nos contratos)

### 3.1 Regras específicas do domínio Digna (preservadas da Constituição de IA v2.0)

1. **Anti-Float.** Proibido `float`/`float32`/`float64` para valores financeiros ou de tempo.
   Obrigatório `int64` (centavos, minutos). Exceção só para formatação de exibição em template.
   Validação: `grep -r "float[0-9]*" modules/` deve retornar só logs/comentários.
2. **Soberania de dados.** Um arquivo SQLite isolado por entidade; `central.db` só para relações
   inter-tenant. Proibido JOIN entre bancos de entidades diferentes. Acesso sempre via
   `LifecycleManager`. Exit power: usuário pode levar seu `.db` para qualquer sistema compatível.
3. **Cache-proof templates.** Templates `*_simple.html`, carregados com `template.ParseFiles(...)`
   dentro do handler — nunca `ParseGlob`, variável global de template ou `{{define "content"}}`
   parcial. `BaseHandler` (`modules/ui_web/internal/handler/base_handler.go`) gerencia o
   `TemplateManager` compartilhado.
4. **Clean Architecture + DDD por módulo.** `internal/domain` sem import de `sql`/`http`/framework;
   `internal/service` depende de interfaces (`Repository`), não de implementação concreta;
   `internal/repository` implementa via `LifecycleManager`; `internal/handler` fica isolado na
   camada HTTP (`ui_web`).
5. **Pedagogia social (RF-30).** Linguagem popular, sem jargão técnico, em toda interface do
   produtor; usuário com 5ª série deve entender sem ajuda externa. Campo técnico tem botão "?"
   linkado a `/help/topic/{key}` (tabela `help_topics` em `central.db`).
6. **Princípio "nenhum dado digitado duas vezes".** Módulo novo (Motor de Indicadores, Portal de
   Oportunidades, Rede Digna) consome dados já capturados pelo ERP; nunca exige reentrada de
   CNPJ, faturamento ou outro campo já existente no perfil da entidade.
7. **Laicidade do produto.** Teologia pode informar decisão de design internamente
   (`docs/04_governance/`), mas a interface do usuário final nunca expõe conteúdo religioso
   explícito. Canal de distribuição via igrejas/comunidades de fé é estratégico, não doutrinário.

Qualquer exceção a estas sete regras exige registro aqui, com motivo — mesma condição que as
regras padrão do método, seção 3.2.

### 3.2 Regras padrão do método (`metodo-ia-dev`; não remover sem registrar o motivo aqui)

8. **Clean Code e SOLID em todo código novo ou alterado, sem abstração especulativa.** Nomes que
   revelam intenção, funções pequenas e coesas, responsabilidade única, baixo acoplamento, sem
   duplicação relevante. SOLID reduz acoplamento que já existe no código tocado, não antecipa
   extensão hipotética — a Navalha de Occam do contrato prevalece. Interface com uma única
   implementação, factory sem variação real ou camada extra sem necessidade presente é violação
   desta regra, não zelo.
9. **Qualidade de código verificável por ferramenta, não só por leitura.** Lint/análise estática
   com regras de tamanho de função e complexidade ciclomática, e detector de duplicação quando a
   stack oferecer — comando(s) exatos entram na seção 2 acima e em todo contrato que crie/altere
   código. Até `ING-00` concluir o bootstrap, este comando é só `go vet` (fraco); contrato de
   código deve citar essa lacuna, não fingir que está coberta.
10. **Cobertura de testes unitários proporcional ao risco.** Código novo/alterado em lógica de
    negócio, cálculo, parsing, integração ou decisão exige teste que cubra comportamento novo e
    casos de borda. Bugfix: teste reproduz o defeito antes da correção (vermelho→verde). Cobertura
    de linhas/branches alteradas não pode regredir frente à baseline registrada no contrato.
    Limiar mínimo deste projeto: 80% geral, >90% em handlers (preservado da governança anterior).
11. **Segredo: scan em todo commit, sem exceção e sem aceitação de risco.** Scan de
    segredo/credencial (`gitleaks`, já instalado nesta estação) obrigatório antes de todo commit,
    sobre o diff staged, imediatamente antes de comitar — não só pré-validação do estado anterior.
    Achado de segredo é sempre **BLOQUEIO**: remover/rotacionar antes de comitar, nunca aceitar o
    risco.
12. **Vulnerabilidade de dependência: separar por origem antes de bloquear.** Auditoria de
    dependências (`govulncheck`, quando `ING-00` instalar) obrigatória quando disponível. Achado
    alto/crítico **introduzido ou agravado por esta tarefa** é **BLOQUEIO**. Achado
    **pré-existente e fora do escopo** não bloqueia a tarefa atual — só o planejador/humano decide
    aceitar o risco, registrando aqui pacote, severidade, dono e prazo (ou abrindo item de
    backlog). O executor nunca aceita esse risco por conta própria.
13. **Dependência nova só por decisão nomeada no contrato.** Adicionar pacote ao `go.mod`/lockfile
    é decisão de arquitetura, não do executor. Só permitida quando o contrato nomear exatamente o
    pacote, a versão e o registro/fonte verificados. Nome "lembrado" pelo executor, sem checar o
    registro real, é **BLOQUEIO**. Preferir o que já está no projeto ou na biblioteca padrão de Go
    antes de propor dependência nova.
14. **Integridade dos gates — config e teste existentes são somente leitura por padrão.** Arquivo
    de configuração de lint/complexidade/duplicação/cobertura/scan de segredo (quando `ING-00`
    criar `.golangci.yml`, config do `gitleaks` etc.) e teste já existente não entram na lista de
    "arquivos que o executor pode alterar" por padrão, mesmo tocando o mesmo módulo. Alterar exige
    autorização nominal no contrato, com motivo. Remover, pular (`t.Skip`) ou enfraquecer teste
    existente, ou suprimir alerta nova (`//nolint`, `# nosec`, `# gitleaks:allow` ou equivalente)
    sem essa autorização explícita, é proibido.
15. **Confidencialidade decide o provedor; custo não decide confidencialidade.** A classificação da
    seção 2 (**sensível**) restringe quais ferramentas/modelos/planos são elegíveis para tarefa
    deste repositório, antes de qualquer critério de custo/quota de `FERRAMENTAS.md`. Não usar
    endpoint gratuito que retenha/treine com os dados, mesmo sendo a opção mais barata ou
    disponível. Na dúvida sobre a política de retenção de um provedor, tratá-lo como não elegível
    até confirmar.

## 4. Regras de engenharia e edição

- Convenções Go (`gofmt`), Conventional Commits (preservado da governança anterior).
- Templates HTML seguem a nomenclatura `*_simple.html`; novo template entra na navegação de todos
  os `*_simple.html` relevantes (antipadrão documentado: "template sem padrão de navegação").
- Handler novo estende `BaseHandler` para reaproveitar funções de template (incluindo a função
  `dict`, já usada por todos os handlers desde o commit `5df629f`).
- Clean Code e SOLID (seção 3.2, regra 8) valem como convenção de edição: ao tocar uma função ou
  classe, deixá-la pelo menos tão legível e coesa quanto estava — sem expandir o escopo da tarefa
  só para refatorar algo não relacionado.
- Importar pacote `internal` de outro módulo Go é proibido (antipadrão documentado); usar API
  pública em `pkg/` ou mock inicial.

## 5. Arquivos/repositórios somente leitura

- `docs/01_project/` a `docs/07_testing/`, `docs/analysis/`, `docs/learnings/`,
  `docs/archive/` — documentação histórica do modelo de trabalho anterior (sessões via OpenCode);
  não é mais a fonte de regras obrigatórias (ver nota no topo deste arquivo), mas continua sendo
  evidência real do que foi decidido e entregue — não reescrever retroativamente para "parecer"
  que sempre seguiu o método novo.
- `work_in_progress/archive/` — histórico de sessões do fluxo anterior; preservar como registro,
  não limpar.
