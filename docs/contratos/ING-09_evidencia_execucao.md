# ING-09 (v2) — Dossiê de execução (executor)

Executor: OpenCode CLI, modelo `opencode-go/glm-5.3-flash`. Data: 2026-12-12.
Diretório de trabalho efetivo: `/tmp/claude-1000/scratchpad/digna-ing09` (workspace mapeado;
os caminhos `/home/ze-eduardo/Documentos/desenv/digna-workspace` do contrato correspondem a
esta raiz na sessão).

## 1. Pré-validações (seção 5.1) — baseline confirmada

- `git status --short`: somente `?? docs/contratos/ING-09.md` (o próprio contrato) — nenhum
  arquivo rastreado modificado antes da execução.
- `grep "playwright-community/playwright-go"`: presente em `go.mod:7` e em exatamente os 4
  arquivos listados (`e2e_otimizado_test.go:14`, `e2e_pdv_estoque_caixa_test.go:14`,
  `e2e_rf12_accountant_link_test.go:14`, `e2e_simplificado_test.go:13`) — nem mais, nem menos.
- `grep -c "func TestE2E_"`: otimizado=2, pdv=3, rf12=1, simplificado=2. Os 6 testes da
  seção 6 existem; `TestE2E_Supply_Purchase_Flow` está em `e2e_pdv_estoque_caixa_test.go:596`.

## 2. Comandos executados e resultados essenciais (seção 5.2–5.5)

| Comando | Resultado |
|---|---|
| `go get github.com/mxschmitt/playwright-go@v0.6401.0` | OK — resolveu exatamente a versão fixada no contrato (sem patch divergente) |
| `sed` troca de import nos 4 arquivos | OK — só a string do caminho, 1 linha por arquivo |
| `go mod tidy` | OK — removeu `playwright-community/playwright-go` e o indirect `go-jose/v3` (era dependência transitiva da biblioteca antiga; nenhum `.go` de `ui_web` importa `go-jose` — verificado por `grep -rn "go-jose" --include="*.go"` = vazio) |
| `go build ./...` | OK — **sem erro**; a API nova é compatível com todo o uso nos 4 testes (a pré-morte do contrato não se concretizou) |
| `go run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium` | **Parcial** — ver nota abaixo |
| `go run github.com/mxschmitt/playwright-go/cmd/playwright install chromium` (sem `--with-deps`) | OK — baixou Chrome Headless Shell 156.0.8078.4 (playwright chromium-headless-shell v1248) via o novo mecanismo (Node.js + npm playwright) |
| `go test -run "TestE2E_Simplificado" -v` | FAIL por outros motivos (ver seção 3); `grep -c "please install the driver"` = **0** |
| `govulncheck ./...` (GOTOOLCHAIN=go1.26.12) | "No vulnerabilities found." |
| `git add <7 arquivos>` + `gitleaks protect --staged -v` | "no leaks found" |
| `python3 yaml.safe_load('.github/workflows/ci.yml')` | "YAML OK" |

**Nota sobre `install --with-deps`:** a variante com `--with-deps` falhou **apenas localmente**
porque o passo de dependências do sistema precisa de `sudo` com senha (mensagem: "sudo: uma
senha é necessária" → "Failed to install browsers"). Isso é limitação do ambiente local, não do
mecanismo novo: o download do browser em si (`install chromium`) concluiu sem erro, e no CI o
runner `ubuntu-latest` tem sudo sem senha, então o passo adicionado ao `ci.yml` (que usa
`--with-deps`) não é afetado. Os testes E2E abriram o Chromium e renderizaram páginas,
confirmando que as libs de sistema necessárias já existem nesta máquina.

## 3. Resultado dos 6 testes `TestE2E_*` (cada um rodado isolado com `-run`; logs em
`/tmp/ing09_otimizado.txt`, `/tmp/ing09_rf12.txt`, `/tmp/ing09_supply.txt`,
`/tmp/ing09_pdvbtn.txt`, `/tmp/ing09_fluxocompleto.txt`, `/tmp/ing09_simplificado.txt`)

Em **todos** os 6: `grep -c "please install the driver"` = **0** — o problema-alvo do contrato
(driver ausente) está resolvido.

| Teste | Resultado | Detalhe |
|---|---|---|
| `TestE2E_Otimizado` | FALHOU por outro motivo | Subtestes `Dashboard` ("Title doesn't contain 'Digna': " — título vazio) e `Caixa_API_Rapida` ("Expected status 200, got 400") falham; PDV_Interface, Venda_API_Rapida e Venda_Real passam |
| `TestE2E_PDV_Estoque_Caixa_FluxoCompleto` | FALHOU por outro motivo | `strict mode violation: locator('input[name='entity_id']') resolved to 5 elements` ao preencher login — **mesma classe do achado já registrado (ING-10/12/13, testes de entity_id)**, fora do escopo |
| `TestE2E_PDV_RegisterSale_Button` | **PASSOU** (0.92s) | — |
| `TestE2E_RF12_AccountantLink` | FALHOU por outro motivo | "Expected title to contain 'Gerenciar Vínculos Contábeis', got: Login - Digna - Digna v2 - TESTE" + 4 conceitos não encontrados na página de ajuda |
| `TestE2E_Simplificado` | FALHOU por outro motivo | Elementos não encontrados (`#product`, `#quantity`, `#display`, `#amount`, links PDV/Caixa) e, em cascata, `panic: nil pointer dereference` em `e2e_simplificado_test.go:160` (`productSelect` é nil quando `QuerySelector` falha sem erro) |
| `TestE2E_Supply_Purchase_Flow` | **PASSOU** (4.21s) | — |

Nenhuma dessas falhas foi corrigida, conforme determina o contrato — são achados novos/registrados
a tratar em contratos próprios.

## 4. Diffs (seção 8 do template)

- `modules/ui_web/go.mod`: 1 linha de require trocada
  (`playwright-community/playwright-go v0.5700.1` → `mxschmitt/playwright-go v0.6401.0`) +
  remoção do indirect `go-jose/v3` feita pelo `go mod tidy` prescrito no contrato.
- `modules/ui_web/go.sum`: entradas da lib antiga/removidas trocadas pelas da nova; sem
  nenhuma outra alteração de conteúdo.
- Os 4 `e2e_*_test.go`: **exatamente 1 linha alterada em cada** — a linha de import
  (`git diff --cached --stat`: `2 +-` por arquivo). Nenhum identificador, alias ou lógica
  alterados.
- `.github/workflows/ci.yml`: +6 linhas no job `test`, entre `setup-go` e o passo de testes
  (antes do loop `for mod in modules/*/`), nome "Instala driver Playwright (chromium) para
  ui_web", `working-directory: modules/ui_web`. Nenhum outro job ou passo tocado.

## 5. Supressões de alerta / testes removidos ou alterados nesta tarefa

**Nenhuma.** Nenhum teste removido, renomeado, `t.Skip` adicionado, nem supressão de lint/vuln.

## 6. Arquivos de produção

**Nenhum handler de produção (`internal/handler/**`) ou qualquer outro arquivo fora da lista
autorizada foi tocado** — `git status --short` final lista somente os 7 arquivos autorizados
como `M` (staged) e o contrato `??`.

## 7. Lacunas não resolvidas / declarações explícitas

1. `install --with-deps` não pôde concluir localmente (sudo com senha) — ver nota na seção 2;
   validado o subconjunto sem `--with-deps`, e o mecanismo de download novo funciona.
2. Os 4 testes que falham por outros motivos permanecem falhando (2 falhas parecem
   pré-existentes — classe entity_id/ING-10..15 — e 2 são achados novos a triar: título vazio
   do dashboard e nil-pointer do Simplificado). Não houve como comparar contra a lib antiga,
   pois ela não roda mais (o motivo desta tarefa).
3. Não houve commit/push/PR — alterações ficaram **staged** (o `git add` da seção 5.4 do
   contrato é pré-requisito do `gitleaks protect --staged`); o orquestrador decide o commit
   após a validação/revisão a frio.

## 8. Critérios de aceitação (seção 6 do contrato) — checklist

- [x] `go.mod`/`go.sum` referenciam exatamente `github.com/mxschmitt/playwright-go v0.6401.0`
- [x] `go build ./...` em `ui_web`: sem erro
- [x] Nenhum dos 4 arquivos tem linha alterada além do import (stat: `2 +-` cada)
- [x] `install --with-deps chromium`: **parcial** (falha só na etapa sudo local; download do
      driver/browser OK; passo de CI idêntico é viável no runner) — desvio documentado
- [x] Nenhum dos 6 testes produz "please install the driver" (0 ocorrências em todos); 2
      passam, 4 falham por outros motivos com mensagens exatas na seção 3
- [x] `ci.yml` YAML válido; nenhum outro job/passo alterado
- [x] `govulncheck`: sem vulnerabilidade
- [x] `gitleaks`: sem achado
