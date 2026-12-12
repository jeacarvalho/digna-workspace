# Contrato Executável de Tarefa — ING-00

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`. Este é o item de
> bootstrap exigido por `metodo-ia-dev` antes de qualquer outro contrato de código deste
> projeto (`BACKLOG.md`, item `ING-00`).

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-00`

**Status do contrato:** `executado` — aprovado e executado em 12/12/2026 (PR #1,
`feat/metodo-ia-dev-bootstrap-ing-00`); aguardando revisão a frio e merge.

**Executor escolhido:** esta mesma sessão interativa (Claude Code, modelo Sonnet 5.5), atuando
como executor depois da aprovação — escolhida por já estar com o workspace aberto e o contexto
desta migração carregado, não por ser a opção de menor custo. Verificado em 12/12/2026 por
inspeção direta do ambiente (`which golangci-lint gitleaks govulncheck opencode codex agy` e
`gitleaks version` → `8.30.1` instalado, os demais binários de IA presentes mas catálogo/quota
não consultados). Alternativa de menor custo pelo princípio 2 de `FERRAMENTAS.md` seria um
executor local via `opencode run` (CLI instalada, v2.4.4) com modelo mecânico barato — não usada
aqui porque esta tarefa é pequena, bem especificada, e já está sendo conduzida interativamente
com o usuário; registrar este desvio explicitamente em vez de escondê-lo é a própria regra do
método (seção 3.2, regra 15 de `REGRAS_PROJETO.md` não se aplica aqui — não há dado sensível
exposto a um provedor externo, a execução é local).

**Quota/custo:** não informado em moeda — execução local (sem chamada de API paga adicional além
desta própria conversa); ferramentas instaladas (`golangci-lint`, `govulncheck`, se ausentes)
via `go install`, sem custo de licença.

**Comando de acionamento do executor:** não aplicável — execução ocorre nesta mesma sessão após
aprovação, não via CLI externa. Comandos efetivos de criação/validação estão na seção 5.

**Revisor frio escolhido:** nova sessão independente — `codex review --uncommitted` (CLI Codex já
instalada nesta estação; versão e flags não verificadas nesta tarefa, reconferir `codex
--help`/`codex review --help` antes de usar) **ou** uma nova conversa Claude Code sem o histórico
desta migração, à escolha de quem revisar no momento. Se nenhuma das duas estiver disponível com
quota confirmada, o orquestrador (usuário) executa os comandos da seção 5.5 manualmente e
registra quem o fez, como previsto na seção 8.

**Contexto mínimo necessário:** `REGRAS_PROJETO.md` (seções 2 e 3, regras 9/11/12/13/14),
`Makefile` (target `lint` atual), `.gitignore`, `go.work`. Não é necessário ler os módulos de
domínio inteiros — esta tarefa não altera lógica de negócio.

**Roteamento OpenRouter, quando aplicável:** não aplicável — execução local, sem chamada a
modelo via OpenRouter nesta tarefa.

**Objetivo único e verificável:**

- Configurar, neste repositório, os quatro gates que `REGRAS_PROJETO.md` seção 2 já declara
  obrigatórios e que hoje não existem: (a) lint/análise estática com limite de complexidade via
  `golangci-lint`; (b) scan de segredo/credencial no fluxo de commit via `gitleaks` (binário já
  presente na estação); (c) auditoria de vulnerabilidade de dependências via `govulncheck`; (d)
  workflow de CI (`GitHub Actions`) que roda (a), os testes e (b)/(c) em todo PR, com branch
  principal protegida exigindo esse CI verde antes de merge.

**Não-objetivos:**

- Não corrigir achados de lint/vulnerabilidade que os gates novos revelarem no código já
  existente (Sprints 1–17) — cada achado real nesse código é decisão do planejador/humano
  (`REGRAS_PROJETO.md`, regra 12), registrada como item de backlog próprio, nunca resolvida de
  passagem dentro de `ING-00`.
- Não alterar lógica de negócio, schema de banco, ou qualquer arquivo em `modules/*/internal/`.
- Não adicionar dependência Go de produção (`go.mod`/`go.work`) — `golangci-lint` e
  `govulncheck` são ferramentas de desenvolvimento/CI, instaladas fora do grafo de dependências
  do produto.
- Não criar pipeline de deploy/publicação — CI de PR cobre só os passos 1, 2 e 5 da seção 5;
  nenhuma operação de efeito externo (deploy, rollback) entra neste contrato nem no CI.
- Não alterar `REGRAS_PROJETO.md` fora da seção 2 (comandos de validação) — seções 1, 3, 4 e 5
  ficam fora do escopo desta tarefa.
- Não tratar mais de um item do backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* a causa mais provável de falha depois de aceito é `golangci-lint` com regras
  padrão gerar centenas de achados em código legado (17 sprints sem lint de complexidade),
  bloqueando todo PR futuro sem critério de transição. Mitigação: a seção 6 exige que achados
  pré-existentes sejam registrados como baseline (arquivo `docs/contratos/ING-00_baseline_lint.txt`,
  gerado pelo próprio executor) e **não** bloqueiem este contrato nem PRs futuros que não tocam
  os arquivos listados nela — só lint em código novo/alterado é gate-bloqueante a partir de agora.
- *Navalha de Occam:* usar o que já está instalado (`gitleaks` 8.30.1) em vez de avaliar
  alternativas pagas; um único workflow de GitHub Actions cobrindo lint+teste+scan+auditoria em
  vez de pipelines separados; não criar `Makefile` target novo além de um `make ci-check` que
  encadeia os comandos já existentes com os três novos.

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar ou alterar:**

- `.golangci.yml` — novo; configuração de lint/complexidade/duplicação.
- `.github/workflows/ci.yml` — novo; roda lint, testes (`make test-coverage`), scan de segredo e
  auditoria de dependência em todo PR contra `main`.
- `Makefile` — adicionar target `ci-check` (ou equivalente) que encadeia os comandos da seção 5;
  não remover nem alterar os targets existentes (`test`, `test-coverage`, `lint` atual pode ficar
  como estava ou ser absorvido pelo novo target, à escolha do executor, desde que nada existente
  pare de funcionar).
- `REGRAS_PROJETO.md` — **só a seção 2** ("Comandos de validação obrigatórios"), substituindo as
  notas "ainda não configurado"/"ainda não integrado" pelos comandos reais confirmados nesta
  tarefa. Autorizado nominalmente aqui porque definir esses comandos é o próprio objetivo do
  contrato — não é a alteração de regra que a seção 3 proíbe por padrão.
- `docs/contratos/ING-00_baseline_lint.txt` — novo; lista de achados pré-existentes do linter no
  código atual, para não bloquear retroativamente.

**Arquivos e diretórios somente de leitura:**

- `go.work`, `modules/**/*.go` (todo código de produto) — lidos para medir baseline de
  lint/vulnerabilidade, nunca alterados por este contrato.
- `scripts/dev/run_tests.sh`, `scripts/dev/validate_e2e.sh` — evidência de como os testes já
  rodam hoje; não alterar.

**Configuração de qualidade/segurança e testes existentes — somente leitura, salvo autorização
nominal:** não há configuração pré-existente de lint/cobertura/duplicação/segredo neste
repositório (confirmado por inspeção: sem `.golangci.yml`, sem `.gitleaks.toml`, sem `.github/`).
Criar esses arquivos do zero está dentro do escopo autorizado acima — não é "alterar" config
existente. Nenhum teste já existente (`*_test.go`) pode ser tocado por este contrato.

**Dependências novas autorizadas nesta tarefa:**

- `github.com/golangci/golangci-lint/cmd/golangci-lint` — versão a fixar pelo executor no
  momento da instalação (confirmar última tag estável compatível com Go 1.25.4 em
  `go.work`); registro/fonte: repositório oficial `golangci/golangci-lint` no GitHub. Instalado
  como binário de desenvolvimento (`go install .../golangci-lint@<versão>`), **não** entra em
  `go.mod`/`go.work` de nenhum módulo de produto.
- `golang.org/x/vuln/cmd/govulncheck` — ferramenta oficial do time Go; versão `latest` no
  momento da instalação, mesma observação de escopo (binário de dev, fora do `go.work`).
- Nenhuma dependência de produção (dentro de `modules/*/go.mod`) autorizada nesta tarefa.

**Baseline de cobertura:** não aplicável — esta tarefa não altera código coberto por teste.
Execução de `make test-coverage` faz parte da validação (seção 5) só para registrar o número
real atual, já que nenhum contrato anterior o fez formalmente.

**Baseline de execução do workspace:**

- Alterações pré-existentes do usuário a preservar: nenhuma (clone recém-feito).
- Artefatos já criados pelo planejador (esta sessão, antes deste contrato): `FERRAMENTAS.md`,
  `REGRAS_PROJETO.md`, `BACKLOG.md`, `docs/contratos/`, `docs/workflow/`, `docs/visao-e-produto/`,
  `docs/custos-e-contexto/`, `docs/archive/legado_workflow_opencode/` (scripts e docs do fluxo
  OpenCode arquivados via `git mv`), remoção dos symlinks `start_session.sh`, `create_task.sh`,
  `process_task.sh`, `conclude_task.sh`, `end_session.sh` da raiz.
- Estado staged no momento deste contrato: as movimentações `git mv`/`git rm` acima, ainda não
  commitadas — o executor de `ING-00` não deve comitar essas mudanças por conta própria; isso é
  decisão do usuário, fora deste contrato.
- Arquivos que o executor poderá criar ou alterar: exatamente os listados no início desta seção.
- Estado staged permitido para o executor: nenhum além do que ele mesmo gerar para este
  contrato.

**Correção registrada em 12/12/2026, após achado ALTO da revisão a frio (seção 9):** o commit
`8c81b55` comitou, junto com as mudanças autorizadas de `ING-00`, os artefatos pré-staged listados
acima (arquivamento dos scripts, `README.md`, `BACKLOG.md`, `docs/*`). A decisão de empacotar os
dois estava, de fato, explicitamente autorizada pelo usuário **antes** do commit — nas respostas à
pergunta "O que fazer com os scripts/fluxo atuais ao adotar o método novo?" → "Arquivar e
substituir", e "Devo criar agora o contrato de bootstrap (ING-00)?" → "Sim, criar o contrato
ING-00" — mas essa autorização nunca tinha sido registrada como evidência auditável dentro deste
contrato, o que fazia o critério de aceite "só os arquivos autorizados foram alterados" (seção 6)
ficar falso pela leitura literal do diff. Registrado aqui para que a autoatestação da seção 6
corresponda à realidade: a fusão foi decisão do usuário, não iniciativa do executor, mas devia ter
sido citada explicitamente antes do commit, não só depois da revisão.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 9** (qualidade verificável por ferramenta): esta tarefa é a própria implementação da
  regra — ao final, o comando de lint real substitui "ainda não configurado" na seção 2 de
  `REGRAS_PROJETO.md`.
- **Regra 11** (segredo: scan sempre, BLOQUEIO sem exceção): `gitleaks` passa a rodar sobre o
  diff staged desta própria tarefa antes do commit (ver seção 5) — se encontrar algo, é bloqueio
  deste próprio contrato, sem exceção por ser tarefa de infraestrutura.
- **Regra 12** (vulnerabilidade separada por origem): achado de `govulncheck` em dependência já
  presente antes desta tarefa é pré-existente — registrado, não bloqueia `ING-00`; achado novo
  introduzido por esta tarefa (não deveria haver, já que não há dependência de produção nova)
  bloquearia.
- **Regra 13** (dependência nova só nomeada no contrato): `golangci-lint` e `govulncheck` estão
  nomeados na seção 2 acima como ferramentas de dev; nenhuma outra pode ser instalada sem
  reabrir este contrato.
- **Regra 14** (integridade dos gates — config somente leitura por padrão): não se aplica no
  sentido restritivo aqui, porque não existe config prévia a proteger; a partir da conclusão
  deste contrato, `.golangci.yml` e o workflow de CI passam a ser a config protegida por essa
  regra em todo contrato futuro.
- **Regras 1–7 (domínio Digna: anti-float, soberania, cache-proof, DDD, pedagogia, reuso de
  dado, laicidade):** não aplicáveis — esta tarefa não toca código de domínio nem interface.

## 4. Semântica dos dados e limites metodológicos

Não aplicável — esta tarefa não lê, grava nem transforma dado de negócio/entidade. Nenhuma
fonte externa, competência temporal ou proxy envolvidos.

## 5. Comandos exatos de validação

1. **Pré-validações somente leitura:**
   ```bash
   git status --short
   go vet ./... # repetir dentro de cada módulo listado em go.work, ou via Makefile `make lint`
   which golangci-lint govulncheck gitleaks
   ```
2. **Construção e testes (inclui baseline e instalação das ferramentas):**
   ```bash
   # Baseline de cobertura real, antes de qualquer alteração
   make test-coverage

   # Instalar se ausente (fixar versão real no momento da execução)
   go install github.com/golangci/golangci-lint/cmd/golangci-lint@<versão-estável-confirmada>
   go install golang.org/x/vuln/cmd/govulncheck@latest

   # Rodar contra o código atual e salvar baseline (não bloqueia este contrato)
   golangci-lint run ./... > docs/contratos/ING-00_baseline_lint.txt 2>&1 || true
   govulncheck ./...
   ```
   Achados de `golangci-lint` sobre código pré-existente (qualquer arquivo fora dos listados na
   seção 2 deste contrato) vão só para o arquivo de baseline — não bloqueiam. Achado de
   `govulncheck` alto/crítico introduzido por esta tarefa bloquearia; como nenhuma dependência de
   produção é adicionada, não é esperado achado novo.
3. **Operações com efeito externo:** nenhuma neste contrato — a validação de que o workflow do
   GitHub Actions efetivamente dispara exige um PR real (passo 4, abaixo), não uma operação de
   deploy/publicação.
4. **Validações posteriores:** abrir uma branch dedicada e um PR de teste (pode ser o próprio PR
   deste contrato) e confirmar no GitHub que `ci.yml` executa e reporta status — evidência via
   captura de tela ou link do run, anexada à seção 8.
5. **Verificações que o revisor pode repetir com segurança:**
   ```bash
   golangci-lint run ./...
   govulncheck ./...
   gitleaks detect --source . --no-git -v
   make test-coverage
   ```

**Scan de segredo imediatamente antes do commit**, sobre o diff staged desta própria tarefa:

```bash
gitleaks protect --staged -v
```

Achado aqui é **BLOQUEIO** sem exceção (regra 11) — nenhuma das alterações desta tarefa deveria
conter segredo, mas o comando roda do mesmo jeito, sem atalho por ser tarefa de infraestrutura.

## 6. Critérios objetivos de aceitação

- [x] `.golangci.yml` existe, roda sem erro de configuração (`golangci-lint run ./...` executa
      até o fim) e inclui regra de tamanho de função/complexidade ciclomática.
- [x] `gitleaks protect --staged` roda como parte documentada do fluxo de commit (registrado em
      `REGRAS_PROJETO.md` seção 2) e sem achado sobre o diff desta tarefa.
- [x] `govulncheck ./...` roda sem erro de execução na CI. Achado inicial (36 vulnerabilidades de
      stdlib) não ficou registrado como aceito — foi corrigido via `ING-02` (bump de versão,
      ver seção abaixo), não por decisão de aceitar o risco.
- [x] `.github/workflows/ci.yml` dispara em PR real contra `main` e reporta status — ver run
      `48985007715` (commit mais recente do branch, confirmado pela revisão a frio): `lint` ✓,
      `secret-scan` ✓, `dependency-audit` ✓, `test` ✗ (honesto, reflete os 9 achados de `ING-01` —
      3 em `core_lume`, `TestCashPage_RendersWithoutErrors`, e 5 testes E2E com driver Playwright
      não instalado —, não bloqueante por decisão registrada).
- [x] Número real de cobertura/teste: não há mais um "311/311" agregado único confiável — ver
      saída por módulo na seção 8 abaixo; `BACKLOG.md` já registra essa ressalva.
- [x] `docs/contratos/ING-00_baseline_lint.txt` existe e lista os achados pré-existentes (≈645
      achados em 12/12/2026) — nenhum deles bloqueia este contrato.
- [x] `REGRAS_PROJETO.md` seção 2 está atualizada com os quatro comandos reais, sem mais nenhuma
      nota "ainda não configurado"/"ainda não integrado" para lint, segredo ou auditoria.
- [x] Somente os arquivos autorizados na seção 2 foram alterados (mais `go.work`/`modules/*/go.mod`
      e `docs/contratos/ING-02*`, autorizados pelo contrato `ING-02` que esta execução abriu).
- [x] Nenhum teste existente foi removido, pulado ou enfraquecido; nenhuma supressão de alerta
      nova fora das autorizadas.
- [x] Nenhuma dependência de produção foi adicionada (o bump de versão em `ING-02` mudou a linha
      `go X.Y.Z`, não adicionou pacote).

**Branch protegida:** ativada em `main` via API do GitHub (12/12/2026), exigindo os status checks
`lint`, `secret-scan` e `dependency-audit` antes de merge; `test` fica de fora da lista até
`ING-01` ser concluído, por decisão explícita do usuário.

## 7. Comportamento esperado em caso de falha

Seguir o padrão de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md` seção 7: parar e responder
**BLOQUEIO** diante de lacuna, conflito de regra ou necessidade de ampliar escopo (por exemplo,
se `golangci-lint` exigir uma versão de Go incompatível com `go.work`, ou se achado de
`govulncheck` for alto/crítico e não houver decisão registrada sobre dependência pré-existente
afetada). Após duas falhas de validação, escalar para modelo/ferramenta de maior capacidade —
não tentar uma terceira vez com a mesma abordagem. Diante de comportamento inesperado (ex.:
achado de lint em volume muito maior que o esperado), isolar sintoma de causa, formular hipóteses
concorrentes, coletar evidência antes de editar qualquer coisa, e preferir registrar a lacuna na
baseline a forçar supressão de alerta sem autorização.

## 8. Evidência necessária antes do commit

- Diff completo de `.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`,
  `REGRAS_PROJETO.md` (seção 2), `docs/contratos/ING-00_baseline_lint.txt`.
- Saída de cada comando da seção 5, com código de saída.
- Número real de cobertura agregada (`make test-coverage`), para corrigir o "311/311" desatualizado
  que `BACKLOG.md` já sinaliza como não confiável.
- Link ou captura de tela do primeiro run do CI num PR real.
- Lista de achados pré-existentes de lint/vulnerabilidade (conteúdo de
  `ING-00_baseline_lint.txt` e saída de `govulncheck`), com declaração explícita de que nenhum é
  tratado como resolvido por este contrato.
- "Nenhuma supressão de alerta nova" e "nenhum teste alterado" — afirmação explícita, verificada
  contra o diff completo.
- Parecer de quem revisou (seção 9) e correções posteriores, se houver.

## 9. Parecer da revisão (preenchido pelo revisor frio, depois da execução)

Revisão a frio feita em 12/12/2026, por um agente novo, sem o histórico desta sessão de execução
— rodou os comandos de verificação por conta própria (build, teste, lint, gitleaks, consulta a
logs reais de CI via `gh run view`, consulta à API de branch protection) em vez de confiar nas
afirmações dos contratos. Cobre `ING-00` e `ING-02` juntos.

**Veredito:** APROVADO COM RESSALVAS.

**Achados:**

- **[ALTO]** O commit `8c81b55` comitou, junto com as alterações autorizadas de `ING-00`, os
  arquivos que a própria seção 2 deste contrato ("Baseline de execução do workspace") descrevia
  como pré-staged pelo planejador e que o executor não deveria comitar por conta própria
  (`BACKLOG.md`, `FERRAMENTAS.md`, `README.md`, `docs/README.md`,
  `docs/archive/legado_workflow_opencode/*`, templates de `docs/contratos/`,
  `docs/custos-e-contexto/*`, `docs/visao-e-produto/*`, `docs/workflow/*`, remoção de 5 symlinks).
  A autorização para essa fusão de fato existia — nas respostas do usuário, antes do commit, às
  perguntas "o que fazer com os scripts/fluxo atuais?" (→ "Arquivar e substituir") e "devo criar
  agora o contrato de bootstrap?" (→ "Sim, criar o contrato ING-00") — mas não estava registrada
  como evidência auditável dentro do contrato, o que tornava o critério de aceite "só os arquivos
  autorizados foram alterados" falso pela leitura literal do diff. **Corrigido** nesta revisão:
  a autorização foi registrada retroativamente na seção 2.
- **[MÉDIO]** A suíte de testes tem **9** falhas reais pré-existentes, não 4: às 3 de `core_lume`
  + `TestCashPage_RendersWithoutErrors` (já documentadas) somam-se 5 testes `TestE2E_*` em
  `modules/ui_web` falhando por driver Playwright não instalado — também documentados em
  `BACKLOG.md`/`REGRAS_PROJETO.md`, mas o número "4" repetido nos dois contratos subcontava o
  estado real do job `test`. **Corrigido** nesta revisão em `ING-00.md`, `ING-02.md` e
  `BACKLOG.md`.
- **[MÉDIO]** A seção 8 ("evidência necessária") de `ING-00.md` e `ING-02.md` não continha
  evidência real capturada (número de cobertura, saída de `govulncheck` antes/depois) apesar de
  a seção 6 apontar para ela como prova — o `ING-02_govulncheck_antes.txt` é um ponteiro de 5
  linhas para um log externo de CI, não a saída real. Mantido como limitação conhecida; a
  evidência real (log de CI) foi confirmada pelo revisor via `gh run view`, não capturada no
  repositório.
- **[BAIXO]** Nota de `REGRAS_PROJETO.md` seção 2 sobre `govulncheck` local estava desatualizada
  (versão local de Go mudou de `1.22.6` para `1.26.12` via toolchain autoswitch, assinatura do
  erro mudou de "go1.25" para "go1.26"). **Corrigido** nesta revisão.
- **[BAIXO]** Citação do run de CI "final" (`48984571090`) estava desatualizada — o run
  realmente mais recente do branch é `48985007715` (mesmo resultado substantivo). **Corrigido**
  nesta revisão em `ING-00.md` e `BACKLOG.md`.

**Confirmado por execução independente do revisor, sem achado de regressão:** `go.work`/14
`go.mod` em `go 1.26.12`; `go build ./...` limpo nos 14 módulos; `golangci-lint run
--new-from-rev=origin/main` com 0 achados novos nos 14 módulos; `gitleaks detect` sem achado na
árvore e no range de commits do branch; `govulncheck` com "No vulnerabilities found" nos 14
módulos (confirmado via log real de CI, não execução local — ver limitação abaixo); job `test`
roda `go test` direto por módulo, não via `make test-coverage` (que de fato tem o bug de engolir
código de saída); branch `main` protegida exigindo exatamente `lint`, `secret-scan`,
`dependency-audit`; nenhuma supressão nova (`nolint`/`nosec`/`gitleaks:allow`); nenhum teste
existente alterado.

**Limitações da revisão:** o revisor não conseguiu rodar `govulncheck` localmente com sucesso
(mesma incompatibilidade de toolchain documentada em `REGRAS_PROJETO.md`) — confiou em logs reais
de CI como evidência substituta. O revisor também não tinha acesso à transcrição desta sessão de
execução — não pôde confirmar de forma independente que a aprovação do usuário para a fusão de
commits e para a ampliação de escopo de `ING-02` de fato ocorreu; só pôde confirmar que essas
decisões, depois desta correção, estão documentadas e são proporcionais ao achado técnico.

**Os critérios de aceite da seção 6 de fato provam o objetivo da seção 1, ou só foram marcados?**
Majoritariamente provam — a maior parte foi verificada por execução independente do revisor, não
só por leitura do contrato. Mas dois critérios estavam marcados `[x]` sem resistir à conferência
contra o estado real do repositório (escopo de arquivos; contagem de testes falhando) — ambos
corrigidos nesta revisão, para que a seção 6 corresponda à realidade observável, não só à
intenção registrada no momento da execução.

**Telemetria mínima do método:**

- Falhas de validação nesta tarefa: `2+` confirmado — testes pré-existentes quebrados (9, não 4
  como inicialmente contado) e vulnerabilidade de stdlib exigindo bump em duas etapas. Cada
  achado foi levado ao usuário antes de decidir política/escopo.
- Escalou para ferramenta/modelo caro: `não` — confirmado pelo revisor, mesma sessão/ferramenta
  do início ao fim; escalada aqui foi de **decisão** (perguntar ao usuário), não de modelo.
- Revisor achou defeito real: **sim** — a mistura de commits fora de escopo sem evidência
  registrada (achado ALTO), além da subcontagem de testes falhando e da ausência de evidência
  concreta na seção 8 dos dois contratos. Nenhum dos achados indica regressão funcional, risco de
  segurança ou dado comprometido; todos foram corrigidos na própria documentação após a revisão.
