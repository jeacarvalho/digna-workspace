# Contrato Executável de Tarefa — ING-10

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-10` — Testes de `ui_web` desatualizados contra o fallback
antigo de `entity_id` (removido no commit `f00b296`).

**Status do contrato:** `aprovado`.

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md`, seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-10.md \
  "Execute exatamente o contrato anexado (ING-10). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão dos
contratos anteriores.

**Contexto mínimo necessário:** este contrato; `modules/ui_web/internal/handler/dashboard.go`
(linhas 145-161, `HomePage` vs `DashboardPage` — ver achado abaixo); qualquer handler que
retorna "entity_id é obrigatório" (`grep -rn "entity_id é obrigatório" modules/ui_web/internal/
handler`) para confirmar se o parâmetro é lido por `r.URL.Query().Get` ou `r.FormValue`.

**Achado que fundamenta este contrato (investigação já feita, não repetir):**
- Origem confirmada por `git log -S'entity_id é obrigatório'`: commit `f00b296` ("Sprint 17"),
  bem anterior à adoção do método atual, trocou o fallback silencioso
  `entityID = "cooperativa_demo"` por erro explícito 400 em `DashboardPage`/`SocialClockPage`
  (`dashboard.go`) — e o mesmo padrão existe em outros handlers (`pdv_handler.go`,
  `supply_handler.go`, `governance_handler.go`, `legal_handler.go`, `cash_handler.go`,
  `member_handler.go`). É hardening correto (evita vazar dado de uma entidade demo entre
  tenants) — **não alterar nenhum desses handlers**. Os testes afetados nunca foram
  atualizados para esse comportamento.
- `r.FormValue(...)` (usado por ao menos um handler, ex. criação de item de estoque em
  `supply_handler.go:467`) lê tanto o corpo do POST quanto a query string da URL — então
  **adicionar `entity_id=<valor>` à query string da própria URL da requisição de teste
  funciona para os dois padrões** (`r.URL.Query().Get` e `r.FormValue`), sem precisar
  descobrir caso a caso qual dos dois um handler usa.
- **Achado importante, NÃO incluído no escopo deste contrato:** dentro de
  `TestSystem_HandlerRoutes` (`system_integration_test.go`), os casos "Dashboard root" (`/`) e
  "Dashboard with entity" (`/?entity_id=test`) falham com **404**, não 400 — causa diferente,
  confirmada por leitura: `dashboard.go:145-154` (`HomePage`, registrada em `/`) **sempre**
  redireciona para `/login` (`http.StatusFound`), ignorando toda query string; o cliente HTTP
  padrão (`http.Get`) segue o redirect automaticamente, e como o `mux` montado só por este
  teste nunca registra um handler de `/login`, o redirect cai em 404. Adicionar `entity_id`
  **não resolve isso** — é uma decisão de produto/teste diferente (registrar um handler de
  login no mux do teste, ou mudar a expectativa do teste para aceitar 302) que não deve ser
  tomada por conta própria aqui. Estes 2 subtestes ficam **fora de escopo**, continuam
  falhando depois deste contrato, e são achado novo a registrar (ver seção 7/8).

**Testes confirmados (erro 400/"entity_id é obrigatório" direto no log de CI) a corrigir:**
1. `TestSystem_HandlerRoutes/PDV_page`, `/Cash_page` (`system_integration_test.go`) — `GET /pdv`
   e `GET /cash` sem `entity_id`.
2. `TestSystem_NewHandlerValidation/Validate_MemberHandler` (`system_integration_test.go`) —
   `GET /members` sem `entity_id`.
3. `TestPricingCalculatorIntegration/PDV_page_includes_pricing_calculator` (`integration_test.go`)
   — `GET /pdv` sem `entity_id` (linha 60: `httptest.NewRequest("GET", "/pdv", nil)`).
4. `TestSprint05_DoD/Step2_PDVPageAccessible`, `/Step4_SocialClockPage` (`sprint05_test.go`) —
   `GET /pdv` (linha 81) e `GET /social` (linha 136) sem `entity_id`.
5. `TestInterface_Supply/Dashboard_de_Compras`, `/Página_de_Compras`, `/Página_de_Fornecedores`,
   `/Página_de_Estoque` (`test_fluxo_completo_test.go`, em torno da linha 384, slice `pages`
   iterando `page.path` — confirmar os paths exatos lendo o arquivo antes de editar).
6. `TestUnidadesEstoque_E2E` (todos os subtestes) e `TestIntegracaoUnidadesEstoque_FluxoCompleto`
   (`test_unidades_estoque_test.go`, `test_integracao_unidades_test.go`) — requisições a
   `/api/supply/stock-item` (POST) sem `entity_id` no `formData`/na URL.

**Testes a investigar antes de corrigir (erro impresso é de conteúdo, não 400 direto — confirmar
a causa real antes de tocar, não assumir):**
7. `TestAtualizacaoAutomaticaLista_E2E` e `TestCalculoCustoUnitario_E2E`
   (`test_unidades_estoque_test.go`) — mesma suíte do item 6, mesmo padrão de requisição sem
   `entity_id`; a asserção que aparece no log ("item não aparece na listagem",
   "custo unitário não aparece corretamente formatado") é provavelmente consequência downstream
   do 400 anterior na mesma função de teste, não um bug de formatação novo — **ler o teste e
   confirmar isso antes de alterar**. Se, depois de adicionar `entity_id` em todas as
   requisições da função, a asserção de conteúdo ainda falhar por um motivo genuinamente
   diferente, isso é achado novo (fora de escopo, não corrigir, registrar).

**Objetivo único e verificável:**

- Adicionar `entity_id=<valor>` (reaproveitando um valor de teste já usado no mesmo arquivo
  quando existir um — por exemplo `test_coop` em `integration_test.go:149`, `cooperativa_demo`
  em `sprint05_test.go:189`; criar um valor curto e óbvio como `test-entity` só quando o
  arquivo não tiver nenhum precedente) à query string de cada requisição listada nos itens 1 a
  6 acima, e investigar+corrigir (ou registrar achado, se a causa for outra) os itens do grupo
  7 — sem tocar nenhum handler de produção.

**Não-objetivos:**

- Alterar qualquer handler em `modules/ui_web/internal/handler/*.go` — a validação 400 é
  comportamento correto e intencional (hardening de segurança), fica como está.
- Corrigir `TestSystem_HandlerRoutes/Dashboard_root` e `/Dashboard_with_entity` (achado
  diferente, documentado acima — registrar como achado novo, não corrigir aqui).
- Corrigir o cluster de driver do Playwright ausente (`ING-09`, contrato próprio).
- Alterar `REGRAS_PROJETO.md` nem o formato deste template.
- Tratar mais de um item de backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* a causa mais provável de falha é um teste do grupo 7 falhar por um motivo
  genuinamente novo, não relacionado a `entity_id`, e o executor tentar "corrigir" ajustando a
  asserção em vez de parar — mitigado pela seção 7 abaixo, que exige evidência antes de
  qualquer remendo.
- *Navalha de Occam:* a alternativa mais simples seria criar um helper comum
  (`testEntityID()`/`withEntityID(url)`) para todos os arquivos. Rejeitada por agora: os
  arquivos já têm seus próprios padrões de valor de teste (`test_coop`, `cooperativa_demo`,
  IDs gerados por `fmt.Sprintf` com timestamp em alguns E2E) — introduzir um helper novo tocaria
  mais arquivos do que o mínimo necessário só para "ficar bonito"; manter o padrão local de
  cada arquivo é a entrega mínima que resolve o problema real.

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar ou alterar:**

- `modules/ui_web/system_integration_test.go`
- `modules/ui_web/integration_test.go`
- `modules/ui_web/sprint05_test.go`
- `modules/ui_web/test_fluxo_completo_test.go`
- `modules/ui_web/test_unidades_estoque_test.go`
- `modules/ui_web/test_integracao_unidades_test.go`

Somente a URL/query string ou `formData` das requisições listadas na seção 1 — nenhuma outra
linha, nenhuma asserção reescrita (exceto, no grupo 7, se a investigação confirmar que a
asserção em si está testando o conteúdo certo e só precisa da correção de `entity_id` corrente
acima dela).

**Arquivos e diretórios somente de leitura:**

- `modules/ui_web/internal/handler/**` — nenhum handler de produção é alterado.
- Qualquer outro arquivo de teste de `modules/ui_web` não listado acima.

**Configuração de qualidade/segurança e testes existentes — somente leitura, salvo autorização
nominal:** nenhuma autorização adicional nesta tarefa.

**Dependências novas autorizadas nesta tarefa:** nenhuma.

**Baseline de cobertura:** não aplicável diretamente — esta tarefa corrige testes que já
existem (eram contados como falha, não como ausência de cobertura); não deve reduzir a
cobertura hoje medida do pacote raiz `ui_web` nem de `internal/handler` (medir antes e depois
com o comando da seção 5).

**Baseline de execução do workspace:**

- Branch criada a partir de `origin/main`, já incluindo `CRED-05` (commit `601b258`).
- Nenhuma alteração pré-existente do usuário no worktree desta tarefa.

## 3. Regras do projeto que precisam ser preservadas

- **Integridade dos gates (`REGRAS_PROJETO.md`, seção 3):** nenhum teste é enfraquecido — pelo
  contrário, os testes passam a exercitar o caminho real (com `entity_id`), que é o uso
  correto da aplicação; o caminho sem `entity_id` continua coberto por qualquer teste que já o
  testasse deliberadamente (nenhum dos listados tem essa intenção — todos esperavam 200).
- Mesmo padrão de disciplina já usado em `ING-01`: corrigir a asserção/entrada do teste para
  bater com o comportamento real e intencional do sistema, nunca o inverso.

## 4. Semântica dos dados e limites metodológicos

- Não aplicável — tarefa de correção de teste, sem dado de domínio novo.
- **Lacunas que esta entrega não resolve:** `TestSystem_HandlerRoutes/Dashboard_root` e
  `/Dashboard_with_entity` continuam falhando (causa diferente, fora de escopo — ver seção 1);
  qualquer achado novo do grupo 7 que não seja `entity_id` continua falhando e é documentado,
  não corrigido.

## 5. Comandos exatos de validação

1. **Pré-validações somente leitura:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace/modules/ui_web
   go test ./... -cover 2>&1 | grep -E "^(ok|FAIL|---)" > /tmp/ing10_antes.txt
   cat /tmp/ing10_antes.txt
   ```
2. **Construção e teste do artefato:**
   ```bash
   cd modules/ui_web   # a partir da raiz do workspace
   go build ./...
   go test ./... -cover -v 2>&1 | grep -E "^(ok|FAIL|---)" > /tmp/ing10_depois.txt
   diff /tmp/ing10_antes.txt /tmp/ing10_depois.txt
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```
   Critério: todo teste listado na seção 1 (grupos 1-6, e o grupo 7 se a causa raiz for
   confirmada como `entity_id`) deve sair da lista de `FAIL`; `Dashboard_root`/
   `Dashboard_with_entity` continuam em `FAIL` (esperado, fora de escopo) — qualquer OUTRA
   nova entrada em `FAIL` que não estava na baseline é regressão real, **BLOQUEIO**.
3. **Operações com efeito externo:** nenhuma.
4. **Validações posteriores (seguras para o revisor repetir):**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git diff origin/main -- modules/ui_web/*_test.go   # confirma que só query/formData mudou, nenhum handler
   go vet ./modules/ui_web/...
   ```
5. **Scan de segredo, imediatamente antes do commit:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git add modules/ui_web/system_integration_test.go modules/ui_web/integration_test.go \
     modules/ui_web/sprint05_test.go modules/ui_web/test_fluxo_completo_test.go \
     modules/ui_web/test_unidades_estoque_test.go modules/ui_web/test_integracao_unidades_test.go
   gitleaks protect --staged -v
   ```

## 6. Critérios objetivos de aceitação

- [ ] Todos os testes dos grupos 1 a 6 da seção 1 saem de `FAIL` para `PASS`.
- [ ] O grupo 7 sai de `FAIL` se a causa raiz for `entity_id` confirmada; se for outra causa,
      continua `FAIL` e está documentado como achado novo na evidência (seção 8), não corrigido
      às pressas.
- [ ] `TestSystem_HandlerRoutes/Dashboard_root` e `/Dashboard_with_entity` continuam `FAIL`
      (fora de escopo) — não foram "corrigidos" de forma que mascare o problema real
      (ex.: não vale trocar a expectativa do teste para 302 sem essa decisão ser tomada à
      parte).
- [ ] Nenhum handler em `modules/ui_web/internal/handler/*.go` foi alterado.
- [ ] Nenhuma nova falha fora das listadas na seção 1 apareceu (`diff` da seção 5, passo 2,
      só remove entradas de `FAIL`, nunca adiciona).
- [ ] `golangci-lint --new-from-rev=origin/main` em `ui_web`: 0 issues.
- [ ] Scan de segredo sem achado.
- [ ] Nenhuma dependência nova.

## 7. Comportamento esperado em caso de falha

Seguir integralmente o texto do template (`TEMPLATE_CONTRATO_TAREFA.md`, seção 7).
Especificamente para o grupo 7 (`TestAtualizacaoAutomaticaLista_E2E`,
`TestCalculoCustoUnitario_E2E`): ler a função de teste inteira antes de editar, confirmar que
toda requisição HTTP dentro dela já tem `entity_id`, rodar só essa função
(`go test -run TestNomeDaFuncao -v`) e ler a saída. Se a falha persistir por um motivo que não é
"entity_id é obrigatório" nem um 400, **parar** — isso é achado novo, não ampliar o escopo para
corrigi-lo. O mesmo vale para `Dashboard_root`/`Dashboard_with_entity`: não registrar um handler
de login no mux do teste nem mudar a expectativa de 200 para 302 por conta própria — isso é
exatamente o tipo de decisão que cabe ao contrato, não ao executor.

## 8. Evidência necessária antes do commit

Seguir integralmente o texto do template (`TEMPLATE_CONTRATO_TAREFA.md`, seção 8). Adicionar
explicitamente: o `diff` completo de `/tmp/ing10_antes.txt` vs `/tmp/ing10_depois.txt`; se o
grupo 7 não foi corrigido (causa raiz diferente confirmada), a descrição exata do que foi
encontrado ao investigar; confirmação de que `Dashboard_root`/`Dashboard_with_entity` seguem
`FAIL` sem alteração de expectativa.

## 9. Parecer da revisão (preenchido depois da execução)

**Verificação do orquestrador (12/12/2026), reexecutada de forma independente — corrige o
relato do executor em 1 ponto:**

- Confirmado por `go build ./...`, `go vet` e `git diff origin/main -- *_test.go`: nenhum
  handler alterado, só query/formData, exatamente como relatado.
- Grupos 1, 2, 4 e 5 (`TestSystem_HandlerRoutes/PDV_page`+`/Cash_page`,
  `TestSystem_NewHandlerValidation`, `TestSprint05_DoD`, `TestInterface_Supply`): confirmado
  `PASS`, bate com o relato.
- **Grupo 3 (`TestPricingCalculatorIntegration`) — o relato do executor está incorreto.** O
  subteste "Pricing route registered" e "Valid price calculation" passam, mas
  **"PDV page includes pricing calculator" continua `FAIL`** (confirmado reproduzindo com
  `go test -run TestPricingCalculatorIntegration -v -count=1`, sem cache). A edição de
  `entity_id` foi aplicada corretamente e resolveu o 400 original, mas revelou uma causa
  diferente, igual em espírito aos achados dos grupos 6/7: o handler real (`PDVHandler.PDVPage`,
  `internal/handler/pdv_handler.go:195`) renderiza `templates/pdv_simple.html`, que **não
  contém** o container `pricing-calculator-container` nem a palavra "pricing" em lugar nenhum
  (confirmado por `grep -c pricing templates/pdv_simple.html` = 0). Esse elemento só existe em
  `templates/pdv.html`, um template diferente que não é mais o usado pelo handler atual — o
  teste ficou referenciando uma UI que não está mais no caminho de produção. **Não é causa
  `entity_id`, é dessincronia entre teste e template real** — fora do escopo deste contrato
  (handlers/templates são somente leitura), fica documentado como achado novo, não corrigido.
- Grupos 6/7: confirmados exatamente como relatado (3 achados novos — `entityID` hardcoded em
  `GetStockItemsAPI`, resposta do cadastro sem a unidade, escala de `unit_cost` divergente — todos
  fora de escopo, nenhum handler tocado).
- `Dashboard_root`/`Dashboard_with_entity`: confirmado `FAIL`, sem alteração de expectativa.
- `golangci-lint --new-from-rev=origin/main`, `go vet`, `gitleaks protect --staged`: confirmado
  limpo. Cobertura de `internal/handler`: 18,1% antes e depois, sem redução.

**Veredito do orquestrador: APROVADO COM RESSALVA** — o resultado real é *6 de 7* subtestes
visados corrigidos (não 7 de 7 como o relato do executor sugeriu), com um quarto achado novo
(dessincronia `pdv_simple.html`/teste de pricing) a registrar no backlog junto dos outros três.
Nenhum dos quatro achados é causado por este contrato nem por `entity_id`; nenhum handler ou
template foi alterado; os critérios de aceitação de segurança/lint/cobertura seguem cumpridos.
Enviado para revisão a frio independente a seguir; merge só ocorre após o parecer da revisão
também constar aqui.
