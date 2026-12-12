# Contrato Executável de Tarefa — ING-02

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`. Tarefa pequena e bem
> especificada (`FERRAMENTAS.md`, "classes de trabalho"), mas tocando produção/infra (versão do
> toolchain usada em todo o sistema) — contrato completo sem atalho, conforme a regra de
> proporcionalidade do template.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-02`

**Status do contrato:** `em execução` — aprovado pelo usuário em 12/12/2026, nesta mesma sessão,
como resposta direta ao achado do job `dependency-audit` do PR #1 (36 vulnerabilidades reais da
biblioteca padrão do Go em `crypto/tls`/`crypto/x509`, corrigidas em versões já publicadas).

**Executor escolhido:** esta mesma sessão (Claude Code, Sonnet 5.5), pela mesma justificativa de
`ING-00` — tarefa pequena, descoberta durante uma execução já em curso, sem ganho real em
delegar a outra ferramenta no meio do fluxo.

**Quota/custo:** não informado (execução local).

**Comando de acionamento do executor:** não aplicável — execução nesta sessão.

**Revisor frio escolhido:** mesmo plano de `ING-00`, seção 1 (`codex review --uncommitted` ou
nova conversa Claude Code).

**Contexto mínimo necessário:** `go.work`, `modules/*/go.mod` (apenas a linha `go X.Y.Z`),
saída do job `dependency-audit` do PR #1 (36 vulnerabilidades, lista completa em
`docs/contratos/ING-02_govulncheck_antes.txt`, gerada nesta tarefa).

**Roteamento OpenRouter:** não aplicável.

**Objetivo único e verificável:** atualizar a linha `go 1.25.4` para `go 1.25.7` (versão que
corrige todas as 36 vulnerabilidades reportadas: fixes espalhados entre 1.25.5, 1.25.6 e 1.25.7,
logo a mais alta cobre todas) em `go.work` e nos 14 `go.mod` de `modules/*/`, confirmar que
build e suíte de testes não regridem por causa só da troca de versão, e confirmar que
`govulncheck` para de reportar essas 36 vulnerabilidades.

**Não-objetivos:**

- Não corrigir os 4 testes já quebrados de `ING-01` — são falhas de asserção/cwd, não
  relacionadas à versão do Go; continuam fora de escopo aqui.
- Não atualizar nenhuma dependência de terceiros (`go.sum`) além do que `go mod tidy` ajustar
  automaticamente por causa da nova versão mínima — se alguma dependência exigir resolução
  diferente por causa disso, é **BLOQUEIO**, não ampliação silenciosa de escopo.
- Não tratar nenhum outro item do backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito = alguma dependência de terceiros
  ter uma `require` com teto de versão Go incompatível com 1.25.7, quebrando o build. Mitigação:
  rodar `go build ./...` e `go test ./...` em todos os 14 módulos antes de declarar concluído;
  se algo quebrar por causa só da versão, é BLOQUEIO, não tentativa de "arrumar" a dependência
  no mesmo contrato.
- *Navalha de Occam:* mudar só a linha `go X.Y.Z`; não tocar em `require`/`replace` de nenhum
  `go.mod` além do que `go mod tidy` fizer automaticamente.

## 2. Arquivos prováveis de alteração

**Pode criar ou alterar:**
- `go.work` — linha `go 1.25.4` → `go 1.25.7`.
- `modules/*/go.mod` (14 arquivos) — mesma troca de linha; `go mod tidy` se necessário.
- `docs/contratos/ING-02_govulncheck_antes.txt` (novo) — evidência do estado anterior.
- `REGRAS_PROJETO.md` — só a nota de `dependency-audit` na seção 2 (remover a ressalva "achado
  pré-existente"; `dependency-audit` passa a entrar nos checks obrigatórios).
- `BACKLOG.md` — só o próprio item `ING-02` (estado) e a nota de `ING-00`/dependency-audit.

**Somente leitura:** todo o resto de `modules/**/*.go`, `go.sum` de cada módulo (alterado só
via `go mod tidy`, nunca editado manualmente).

**Dependências novas autorizadas:** nenhuma — esta tarefa só muda a versão mínima do compilador,
não adiciona pacote.

**Baseline:** PR #1 aberto (branch `feat/metodo-ia-dev-bootstrap-ing-00`), CI rodada uma vez:
`lint` ✓, `secret-scan` ✓, `test` ✓ (mas sem valor real — ver `ING-01`), `dependency-audit` ✗
(36 vulnerabilidades stdlib). Esta tarefa continua na mesma branch, como commit adicional.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 12** (vulnerabilidade separada por origem): esta tarefa resolve a causa, não só
  registra a decisão — depois dela, não há mais achado pré-existente de `govulncheck` a
  decidir.
- **Regra 13** (dependência nova só nomeada): não aplicável — nenhuma dependência nova.
- **Regra 14** (integridade dos gates): `go.work`/`go.mod` não são "config de gate" no sentido
  da regra, mas ainda assim só estão autorizados aqui porque nomeados nesta seção.

## 4. Semântica dos dados

Não aplicável — mudança de versão de toolchain, sem tocar dado de negócio.

## 5. Comandos exatos de validação

1. **Pré-validação:**
   ```bash
   git status --short
   grep -rn "^go " go.work modules/*/go.mod
   govulncheck ./... > docs/contratos/ING-02_govulncheck_antes.txt 2>&1  # por módulo afetado
   ```
2. **Construção e testes:**
   ```bash
   sed -i 's/^go 1\.25\.4$/go 1.25.7/' go.work modules/*/go.mod
   for m in modules/*/; do (cd "$m" && go build ./... && go test ./... 2>&1 | tail -5); done
   ```
3. **Efeito externo:** nenhum.
4. **Validações posteriores:** push na mesma branch do PR #1; confirmar que o job
   `dependency-audit` da CI passa a reportar `0 vulnerabilidades`.
5. **Repetível pelo revisor:**
   ```bash
   for m in modules/*/; do (cd "$m" && govulncheck ./...); done
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `go.work` e os 14 `go.mod` declaram `go 1.26.12` (versão final, após o adendo de escopo
      abaixo — o objetivo original pedia `1.25.7`, confirmado como etapa intermediária real).
- [x] `go build ./...` e `go test ./...` não introduzem falha nova em nenhum módulo (comparado
      contra o estado documentado em `ING-01` — são **9** falhas já conhecidas, não 4: 3 em
      `core_lume`, `TestCashPage_RendersWithoutErrors`, e 5 testes E2E com driver Playwright não
      instalado em `ui_web`; confirmado por `go test ./...` rodado nesta tarefa e revalidado pela
      revisão a frio — contagem corrigida em 12/12/2026, o contrato original subcontou para "4").
- [x] `govulncheck ./...` não reporta mais as 36 vulnerabilidades originais de
      `crypto/tls`/`crypto/x509`, nem os achados adicionais só corrigidos a partir de `go1.26.9`
      — confirmado via log real da CI (`gh run view`, job `dependency-audit`): "No vulnerabilities
      found" nos 14 módulos.
- [x] Job `dependency-audit` da CI passa no PR #1 (confirmado no run `48985007715`).
- [x] Nenhuma dependência de terceiro foi adicionada ou removida além do que a troca de versão
      exigiu — só a linha `go X.Y.Z` mudou em `go.work`/`go.mod`.

## 7. Comportamento esperado em caso de falha

Se `go build`/`go test` quebrar por incompatibilidade real de alguma dependência com a nova
versão do Go (não apenas pelas 9 falhas já conhecidas de `ING-01`), parar e responder
**BLOQUEIO** — não tentar atualizar a dependência problemática no mesmo contrato.

## 8. Evidência necessária antes do commit

- Diff de `go.work` e dos 14 `go.mod`.
- Saída de `go build`/`go test` por módulo.
- Saída de `govulncheck` antes (`ING-02_govulncheck_antes.txt`) e depois (incluída na seção 9 ou
  no corpo do PR).
- Link do run de CI confirmando `dependency-audit` verde.

## 9. Parecer da revisão

Revisão a frio feita em 12/12/2026, por agente novo sem contexto da execução, cobrindo os
contratos `ING-00` e `ING-02` juntos (parecer completo colado na seção 9 de
`docs/contratos/ING-00.md`). **Veredito: APROVADO COM RESSALVAS.** Achados específicos a este
contrato: a contagem "4 falhas" nas seções 6/7 (texto original) subcontava a realidade (são 9,
incluindo 5 testes E2E com driver Playwright não instalado) — corrigido acima; o adendo de escopo
abaixo foi avaliado como "proporcional e tecnicamente justificado", com uma limitação registrada
pelo revisor: ele não pôde confirmar de forma independente que a aprovação do usuário para a
ampliação de escopo ocorreu (só pôde confirmar que a decisão está documentada e é proporcional).
Nenhum achado de regressão, risco de segurança ou dado comprometido.

## Adendo — escopo ampliado em 12/12/2026

O run real de CI após o bump para `go 1.25.7` revelou que o banco de vulnerabilidades (atualizado
em 11/12/2026) já não cobre mais correção, para várias CVEs novas, na série `go1.25.x` — só em
`go1.26.9` a `go1.26.12`. Objetivo original (seção 1) ampliado, com aprovação explícita do
usuário nesta mesma sessão (pergunta feita via `AskUserQuestion`: "go1.26.x ou parar aqui?" →
"Subir para go1.26.x agora também"): em vez de deixar essas vulnerabilidades como achado
pré-existente registrado (regra 12), subir diretamente para `go 1.26.12` em `go.work` e nos 14
`go.mod`. Build e teste revalidados sem regressão (mesmas 9 falhas de `ING-01`, nenhuma nova). CI
atualizada (`GO_VERSION: "1.26.12"`); resultado do run real registrado no corpo do PR #1.
