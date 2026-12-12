# Contrato Executável de Tarefa — ING-04

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-04`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 (junto com `ING-03`/
`ING-05`, ver `BACKLOG.md`).

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md` seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-04.md \
  "Execute exatamente o contrato anexado (ING-04). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão anterior.

**Contexto mínimo necessário:** `modules/ui_web/go.mod`, `modules/integration_test/go.mod`
(já tem o padrão correto para o mesmo módulo), `go.work`.

**Causa raiz, já reproduzida (não é hipótese):**

```
$ cd modules/ui_web && go mod tidy
go: finding module for package github.com/providentia/digna/legal_facade/pkg/document
go: github.com/providentia/digna/ui_web/internal/handler imports
	github.com/providentia/digna/legal_facade/pkg/document: cannot find module providing package
	github.com/providentia/digna/legal_facade/pkg/document: git ls-remote -q --end-of-options origin
	in .../cache/vcs/...: exit status 128:
	remote: Repository not found.
	fatal: repository 'https://github.com/providentia/digna/' not found
```

`modules/ui_web/internal/handler/legal_handler.go:10` importa
`github.com/providentia/digna/legal_facade/pkg/document`, mas `modules/ui_web/go.mod` não tem
nenhuma entrada (nem `require`, nem `replace`) para `github.com/providentia/digna/legal_facade`
— confirmado por leitura direta do arquivo (6 módulos locais em `require`, nenhum é
`legal_facade`). `go build`/`go test` funcionam normalmente porque `go.work` (raiz do
workspace) lista `./modules/legal_facade` como membro, e o modo workspace resolve o import por
esse caminho local, ignorando `go.mod`. `go mod tidy`, porém, opera em modo módulo (ignora
`go.work`) e tenta resolver o import como um módulo remoto de verdade — falha porque
`github.com/providentia/digna/` não existe como repositório público.

O padrão correto já existe no próprio workspace: `modules/integration_test/go.mod` importa o
mesmo pacote e tem exatamente o par `require .../legal_facade v0.0.0` +
`replace .../legal_facade => ../legal_facade` que falta em `ui_web`.

**Objetivo único e verificável:** fazer `go mod tidy` funcionar em `modules/ui_web` sem alterar
nenhum comportamento do código (é um ajuste de metadados de módulo, não de lógica).

**Não-objetivos:**

- Não mudar nenhum código Go, só os arquivos `go.mod`/`go.sum`.
- Não adicionar `legal_facade` a nenhum outro módulo além de `ui_web`.
- Não investigar se outros módulos têm o mesmo tipo de lacuna (fora de escopo; se o executor
  achar um caso análogo em outro módulo, registrar como achado novo, não corrigir aqui).
- Não tratar `ING-03`/`ING-05`/`ING-06`/`ING-07` neste contrato (um contrato, um item).

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — `go mod tidy` também querer
  atualizar/remover outras entradas de `go.mod`/`go.sum` além da lacuna do `legal_facade` (ex.
  por `core_lume` já estar em `require` indireto hoje e o `tidy` promovê-lo/reorganizar). Isso é
  esperado e aceitável — `go mod tidy` é a ferramenta correta para isso; o que não é aceitável é
  o executor editar manualmente entradas além do que `go mod tidy` gerar.
- *Navalha de Occam:* copiar exatamente o padrão já usado em
  `modules/integration_test/go.mod` (`require github.com/providentia/digna/legal_facade v0.0.0`
  no bloco de `require` apropriado, `replace github.com/providentia/digna/legal_facade =>
  ../legal_facade` no bloco de `replace`), depois rodar `go mod tidy` para deixar `go.sum`
  consistente — não escrever `go.mod` à mão além dessas 2 linhas.

## 2. Arquivos prováveis de alteração

**Pode alterar (autorização nominal, motivo: é o próprio objetivo de `ING-04`):**

- `modules/ui_web/go.mod` — adicionar `require github.com/providentia/digna/legal_facade
  v0.0.0` e `replace github.com/providentia/digna/legal_facade => ../legal_facade`, no mesmo
  padrão de `modules/integration_test/go.mod`. Demais ajustes automáticos de `go mod tidy`
  (reorganização de `// indirect`, etc.) são esperados e permitidos.
- `modules/ui_web/go.sum` — atualizado automaticamente por `go mod tidy`.

**Somente leitura:** qualquer arquivo `.go`; `go.work`; `go.mod`/`go.sum` de qualquer outro
módulo; `.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`.

**Dependências novas autorizadas:** nenhuma — `legal_facade` já é um módulo do próprio
workspace, não uma dependência externa nova.

**Baseline:** `main` em `8905f63`.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 8** (sem abstração especulativa): não aplicável — mudança é só metadado de módulo.
- **Regra 9** (lint): `golangci-lint run --new-from-rev=origin/main` — não deve haver achado
  novo, já que nenhum `.go` muda.
- **Regra 11** (segredo): `gitleaks protect --staged -v` antes do commit.
- **Regra 12** (scan de dependência): esta tarefa É sobre dependências de módulo — confirmar que
  `go mod tidy` não introduz nenhuma dependência externa nova (só resolve um módulo que já é
  local/interno ao workspace).

## 4. Semântica dos dados

Não aplicável — mudança é só de resolução de módulos Go, nenhum dado persistido envolvido.

## 5. Comandos exatos de validação

1. **Pré-validação (confirma o bug antes da correção):**
   ```bash
   cd modules/ui_web
   go mod tidy 2>&1 | tee /tmp/ing04_before.txt
   grep -q "cannot find module providing package" /tmp/ing04_before.txt && echo "BUG_CONFIRMADO"
   ```
2. **Construção e teste, depois da correção:**
   ```bash
   cd modules/ui_web
   go mod tidy && echo "TIDY_OK"
   go build ./... && echo "BUILD_OK"
   go test ./... -timeout 60s 2>&1 | grep -E "^(ok|FAIL)"
   # esperado: mesmo resultado de antes da correção (nenhum teste muda de comportamento;
   # esta tarefa não altera lógica)
   ```
3. **Confirmar que nenhum outro módulo quebrou:**
   ```bash
   cd ../.. && go build ./... 2>&1 | tail -20
   # roda na raiz do workspace (go.work) — esperado: sem erro novo
   ```
4. **Efeito externo:** nenhum.
5. **Validações posteriores:** abrir PR, confirmar CI real (`lint`, `secret-scan`,
   `dependency-audit` verdes).
6. **Repetível pelo revisor:**
   ```bash
   cd modules/ui_web && go mod tidy && git diff --stat
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `go mod tidy` em `modules/ui_web` termina sem erro (exit 0), sem a mensagem "cannot find
      module providing package". Confirmado, inclusive idempotente numa segunda rodada.
- [x] `go build ./...` em `modules/ui_web` e na raiz do workspace: sem erro. Confirmado.
- [x] `go test ./...` em `modules/ui_web`: mesmo conjunto de resultados de antes. **Nota:** este
      branch parte de `main` (sem a correção de `ING-03`), então `TestE2E_RF12_AccountantLink`
      ainda panica pelo registro duplicado de rota `/login` — confirmado ser exatamente a mesma
      causa já documentada em `ING-03`, não relacionada a esta mudança (que só toca
      `go.mod`/`go.sum`, nenhum arquivo `.go`). Comportamento idêntico antes/depois desta
      correção, como exigido.
- [x] Nenhum arquivo `.go` no diff — apenas `modules/ui_web/go.mod` e `modules/ui_web/go.sum`
      (mais `docs/contratos/ING-04.md`, documentação). Confirmado.
- [x] Nenhuma dependência externa nova introduzida — única entrada nova de módulo é
      `github.com/providentia/digna/legal_facade` (já existente no workspace via `go.work`).
      `go.sum` ganhou hashes de `testify`/`go-spew`/`go-difflib`/`yaml.v3`, mas são dependências
      de teste transitivas já existentes de `playwright-go` (confirmado via
      `go mod why -m github.com/stretchr/testify`), não introduzidas por esta mudança.
- [x] `golangci-lint run --new-from-rev=origin/main` — 0 achados novos. Confirmado.
- [x] `gitleaks protect --staged -v` — sem achado. Confirmado.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: `go mod tidy` exigir mudanças em qualquer arquivo `.go` (sinal
de que a causa raiz é mais ampla do que uma lacuna de `require`/`replace`); ou se `go mod tidy`
tentar adicionar uma dependência verdadeiramente externa (fora do workspace) que não seja
`legal_facade`; ou se `go test ./...` depois da correção produzir resultado diferente do que
antes (qualquer teste que passava a falhar, ou vice-versa).

## 8. Evidência necessária antes do commit

- Diff de `go.mod`/`go.sum`.
- Saída de `go mod tidy` antes (erro) e depois (sucesso).
- Saída de `go test ./...` confirmando resultado idêntico ao de antes da correção.
- Link do run de CI real.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

**Execução:** OpenCode/`opencode-go/glm-5.3-flash` — parou antes do commit/push/PR, conforme
instruído no comando de acionamento (ajuste feito depois do achado de processo em `ING-06`).

**Diff:** exatamente os 2 arquivos autorizados — `modules/ui_web/go.mod` (par `require`/
`replace` de `legal_facade` adicionado manualmente, mais o reposicionamento automático de
`sqlite3`/`playwright-go`/`core_lume` de `// indirect` para direto, feito pelo próprio
`go mod tidy`) e `modules/ui_web/go.sum` (hashes atualizados).

**Verificação independente deste orquestrador:**
- `go mod tidy` em `modules/ui_web`: sucesso, sem a mensagem de erro original.
- `go build ./...`: OK.
- `go test -run "TestE2E_RF12_AccountantLink|TestE2E_Simplificado|TestE2E_FluxoCompleto_Validador"`:
  `TestE2E_RF12_AccountantLink` panica — confirmado, por leitura direta da saída, ser exatamente
  o mesmo panic de rota duplicada já documentado em `ING-03` (`e2e_rf12_accountant_link_test.go:65`
  vs `auth_handler.go:166`), não uma regressão desta mudança: este branch parte de `main`, que
  ainda não tem a correção de `ING-03`. Comportamento idêntico ao de antes da mudança de
  `go.mod`/`go.sum` — critério satisfeito (nenhuma mudança de comportamento de teste).
- `golangci-lint run --new-from-rev=origin/main`: 0 achados. `gitleaks protect --staged -v`: sem
  achados.
- Confirmado, lendo o diff, que a única entrada nova de módulo em `require` é `legal_facade`
  (interno ao workspace); as demais dependências novas em `go.sum` são transitivas de teste do
  `playwright-go`, já existente.

**Veredito: APROVADO.** Correção mínima e correta — exatamente o par `require`/`replace` que
faltava, no mesmo padrão já usado em `modules/integration_test/go.mod`. Nenhuma lógica alterada,
nenhuma dependência externa genuína adicionada.
