# Contrato Executável de Tarefa — ING-03

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-03`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 (junto com `ING-04`/
`ING-05`, ver `BACKLOG.md`).

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md` seção 2 (12/12/2026). `digna-workspace` não tem
`.opencode/agents/` próprio — nenhum `--agent` nomeado.

**Quota/custo:** não verificado antes da chamada (sem comando de saldo confirmado nesta estação
para o catálogo `opencode-go`).

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-03.md \
  "Execute exatamente o contrato anexado (ING-03). Pare se a baseline ou o escopo divergirem."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, rodando os comandos da
seção 5 por conta própria (mesmo padrão de `ING-00`/`ING-01`/`GOV-01`).

**Contexto mínimo necessário:** `modules/ui_web/e2e_rf12_accountant_link_test.go`,
`modules/ui_web/internal/handler/auth_handler.go` (seção `RegisterRoutes`).

**Causa raiz, já reproduzida (não é hipótese):**

```
panic: pattern "/login" (registered at
.../modules/ui_web/e2e_rf12_accountant_link_test.go:65) conflicts with pattern "/login"
(registered at .../modules/ui_web/internal/handler/auth_handler.go:166):
	/login matches the same requests as /login [recovered, repanicked]
```

`TestE2E_RF12_AccountantLink` (`modules/ui_web/e2e_rf12_accountant_link_test.go`) chama
`authHandler.RegisterRoutes(mux)` (linha ~58), que já registra `/login` →
`AuthHandler.LoginPage` (`auth_handler.go:166`). Sete linhas depois (linha 65), o próprio teste
registra `mux.HandleFunc("/login", <mock>)` de novo, com um handler **diferente**: um atalho que
só seta os cookies `entity_id`/`user_type` e redireciona para `/accountant/links`, sem passar
pelo formulário de login real — claramente proposital (o teste quer pular o fluxo de login real
via Playwright, não autenticar de verdade). `http.ServeMux.HandleFunc` sempre entra em panic ao
registrar o mesmo padrão exato duas vezes — isso não é comportamento novo do Go, é assim desde
sempre.

Reproduzido isoladamente (`go test -run TestE2E_RF12_AccountantLink -v ./...` em
`modules/ui_web`, 12/12/2026): o panic acontece durante a configuração do teste, **antes** de
`playwright.Run()` ser chamado — ou seja, acontece mesmo com o driver Playwright instalado; não
tem relação com a causa "driver ausente" dos outros 4 testes E2E. `go test` recupera o panic
nesse teste especificamente (`[recovered, repanicked]`), reporta `FAIL`, mas aborta o binário do
pacote inteiro em seguida — nenhum teste depois dele no mesmo binário chega a rodar
(`testing: warning: no tests to run` nos pacotes seguintes do mesmo `go test ./...`).

**Objetivo único e verificável:** eliminar o panic, sem mudar o que o teste verifica nem tocar
código de produção. O mock de `/login` claramente é proposital (atalho de teste) — a correção é
só dar a ele um caminho que não colida com a rota real, já que o teste nunca visita o `/login`
real (`LoginPage`, que só renderiza o formulário — não autenticaria a sessão do jeito que o teste
precisa).

**Não-objetivos:**

- Não tocar `auth_handler.go` nem qualquer código de produção — o bug é só do teste, que registra
  a mesma rota duas vezes por engano/esquecimento, não de uma rota real colidindo com outra.
- Não mudar o comportamento verificado pelo teste (login mock via cookie + redirect para
  `/accountant/links`) — só o caminho HTTP usado para disparar esse mock.
- Não instalar o driver Playwright nem resolver as 4 falhas "driver ausente" já conhecidas
  (`ING-01`) — são causas distintas, sem relação.
- Não tratar `ING-04`/`ING-05` neste contrato (um contrato, um item).

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — algum outro teste do pacote
  também depender implicitamente do `/login` real sendo o único registrado nesse `mux` local (o
  `mux` é criado e descartado dentro da própria função de teste, não é compartilhado entre
  testes — risco baixo, mas confirmar lendo o arquivo inteiro antes de editar).
- *Navalha de Occam:* renomear o padrão de rota do mock (3 ocorrências da string `"/login"` no
  mesmo arquivo: 1 registro + 2 `page.Goto`) para algo que não colida, ex. `/e2e-mock-login`.
  Não remover `authHandler.RegisterRoutes(mux)` (mantém `/logout`, `/api/login`,
  `/api/check-session` registrados, caso algum teste futuro no mesmo arquivo precise deles) e não
  criar abstração nova para "mock de login" — é uma troca de string, nada mais.

## 2. Arquivos prováveis de alteração

**Pode alterar (autorização nominal, motivo: é o próprio objetivo de `ING-03` — corrigir um
teste pré-existente quebrado; regra 14):**

- `modules/ui_web/e2e_rf12_accountant_link_test.go` — renomear as 3 ocorrências do literal
  `"/login"` usadas pelo mock de teste (linha 65 do `mux.HandleFunc`, e as duas chamadas
  `page.Goto(server.URL + "/login")`) para um padrão que não colide com a rota real registrada
  por `auth_handler.go:166`, ex. `/e2e-mock-login`. Nenhuma outra linha deste arquivo deve
  mudar.

**Somente leitura:** `modules/ui_web/internal/handler/auth_handler.go` e qualquer outro arquivo
de produção; `.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`; qualquer outro arquivo de
teste do pacote (confirmar, por leitura, que nenhum outro arquivo registra `/login` do mesmo
jeito — já verificado por este orquestrador: só `sprint05_test.go` e
`e2e_pdv_estoque_caixa_test.go` também usam a string `/login`, mas não dentro desta função de
teste nem no mesmo `mux` — não tocar neles salvo achado novo, e se achar, parar e reportar
`BLOQUEIO` em vez de alterar por conta própria).

**Dependências novas autorizadas:** nenhuma.

**Baseline:** `main` em `8905f63`.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 14** (teste existente só com autorização nominal): esta é exatamente essa autorização,
  concedida acima, com motivo.
- **Regra 8** (sem abstração especulativa): não criar função helper nova para "registrar rota
  mock" — é uma troca de string literal.
- **Regra 9** (lint): `golangci-lint run --new-from-rev=origin/main` sobre o arquivo alterado.
- **Regra 11** (segredo): `gitleaks protect --staged -v` antes do commit.

## 4. Semântica dos dados

Não aplicável — mudança é só de rota HTTP de teste, nenhum dado persistido envolvido.

## 5. Comandos exatos de validação

1. **Pré-validação:**
   ```bash
   git status --short
   cd modules/ui_web && go test -run TestE2E_RF12_AccountantLink -v ./... 2>&1 | grep -c panic
   # esperado: 1 (confirma que o panic ainda existe antes da correção)
   ```
2. **Construção e teste:**
   ```bash
   cd modules/ui_web
   go build ./...
   go test -run TestE2E_RF12_AccountantLink -v ./... 2>&1 | tail -30
   # esperado: sem panic; falha (se houver) só por driver Playwright ausente, igual às outras 4
   go test ./... 2>&1 | grep -E "^(--- FAIL|ok|FAIL|panic)"
   # esperado: TestE2E_Simplificado e TestE2E_FluxoCompleto_Validador aparecem na lista (passam
   # ou falham normalmente, não "somem"); nenhum panic em lugar nenhum da saída
   ```
3. **Efeito externo:** nenhum.
4. **Validações posteriores:** abrir PR, confirmar CI real (`lint`, `secret-scan`,
   `dependency-audit` verdes).
5. **Repetível pelo revisor:**
   ```bash
   go test ./... # em ui_web, raiz do módulo
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `go test ./...` em `modules/ui_web` não produz `panic` causado pelo registro duplicado de
      rota. **Ressalva:** rodar `go test ./...` completo neste branch isoladamente ainda
      encontraria o timeout/panic de `ING-06` (deadlock em `getAccountantLinkService`, corrigido
      em branch/PR próprio — ver `docs/contratos/ING-06.md`) — causa totalmente distinta,
      pré-existente, fora do escopo deste contrato (seção 7 previu exatamente este tipo de
      achado). Confirmado via execução direcionada (`-run`) em vez do pacote inteiro, para não
      depender do merge de `ING-06` primeiro. Critério considerado satisfeito para o escopo
      deste contrato; a suíte completa só fica 100% limpa depois que `ING-03` e `ING-06` (já
      mergeado ou com PR aberto) estiverem ambos em `main`.
- [x] `TestE2E_RF12_AccountantLink` falha normalmente — sem abortar o binário —, só por driver
      Playwright ausente (`Failed to start Playwright: please install the driver (v1.57.0)
      first`), mesma causa das outras 4, nunca mais pelo registro duplicado de rota. Confirmado.
- [x] `TestE2E_Simplificado` e `TestE2E_FluxoCompleto_Validador` chegam a executar e aparecem na
      saída de `go test` — `TestE2E_Simplificado` falha (causa pré-existente e distinta, não
      investigada neste contrato) e `TestE2E_FluxoCompleto_Validador` passa; nenhum dos dois
      "some" por abort do binário. Confirmado.
- [x] Nenhum arquivo de produção foi tocado. Confirmado.
- [x] Apenas `modules/ui_web/e2e_rf12_accountant_link_test.go` aparece no diff de código (mais
      `BACKLOG.md` e os próprios contratos `docs/contratos/ING-03.md`/`ING-06.md`, que são
      documentação, não código de produção ou teste). Confirmado.
- [x] `golangci-lint run --new-from-rev=origin/main` — 0 achados novos. Confirmado.
- [x] `gitleaks protect --staged -v` — sem achado. Confirmado.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: outro arquivo além de
`e2e_rf12_accountant_link_test.go` precisar mudar para resolver o panic (sinal de que a causa
raiz é mais ampla do que esta investigação concluiu); ou se, depois da correção,
`TestE2E_Simplificado`/`TestE2E_FluxoCompleto_Validador` revelarem qualquer outro panic ou
conflito de rota (pode haver mais de um — confirmar e reportar, não silenciar com `t.Skip`).

## 8. Evidência necessária antes do commit

- Diff do arquivo alterado.
- Saída de `go test ./...` em `modules/ui_web`, antes e depois — mostrando a ausência de panic e
  os 2 testes antes bloqueados agora aparecendo na lista de resultados.
- Link do run de CI real.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

**Execução:** OpenCode/`opencode-go/glm-5.3-flash`, dentro do escopo exato do contrato — apenas
as 3 ocorrências de `/login` renomeadas para `/e2e-mock-login` em
`modules/ui_web/e2e_rf12_accountant_link_test.go`. Nenhum arquivo de produção tocado.

**Verificação independente deste orquestrador:**
- `go build ./...` em `modules/ui_web`: OK.
- `go test -run TestE2E_RF12_AccountantLink -v ./...`: sem panic; falha só por
  `Failed to start Playwright: please install the driver (v1.57.0) first` (causa conhecida,
  pré-existente, igual às outras 4 — `ING-01`).
- `go test -run "TestE2E_Simplificado|TestE2E_FluxoCompleto_Validador" -v ./...`: ambos aparecem
  no resultado (`TestE2E_Simplificado` falha por causa distinta e pré-existente não investigada
  aqui; `TestE2E_FluxoCompleto_Validador` passa) — nenhum some por abort do binário.
- `golangci-lint run --new-from-rev=origin/main`: 0 achados. `gitleaks protect --staged -v`: sem
  achados.

**Achado durante a execução (tratado como BLOQUEIO, per seção 7):** ao rodar `go test ./...`
completo (não só `-run` direcionado) para checar a suíte inteira, o binário travou 10 minutos e
abortou com `panic: test timed out after 10m0s` — não pelo bug deste contrato (já corrigido),
mas por um self-deadlock real e severo em `modules/lifecycle/pkg/lifecycle/sqlite.go`
(`getAccountantLinkService`), só alcançável agora que o panic de `/login` não mata mais o
binário antes de chegar em `TestRF12_Integration`. Reportado ao usuário como achado novo
(`ING-06`, severidade alta — bug de produção real, não só de teste); usuário decidiu corrigi-lo
antes de fechar `ING-03` (`docs/contratos/ING-06.md`, [PR #4](https://github.com/jeacarvalho/digna-workspace/pull/4)
— em revisão). A correção de `ING-06` por sua vez desmascarou um terceiro bug latente e distinto
(`ING-07`, janela de data fixa no teste), também registrado e fora de escopo.

**Veredito: APROVADO.** Correção mínima, exatamente como especificada (navalha de Occam —
3 trocas de string, zero lógica nova), sem tocar código de produção, verificada de forma
independente. O critério de "suíte 100% sem panic" só se completa com o merge também de
`ING-06`, já encaminhado em PR próprio — não é uma lacuna deste contrato, é a cadeia de achados
exatamente como a seção 7 previu (confirmar e reportar, não silenciar).

**Confirmação por agente revisor independente (sem contexto desta sessão), PR #5:** reproduziu o
diff, leu o arquivo inteiro, rodou build/testes, **reverteu manualmente a correção e confirmou
que o panic original reaparece exatamente como descrito**, restaurou o código, rodou lint e
`gitleaks` por conta própria. Confirmou ausência de vazamento de escopo (nenhum arquivo de
`ING-06`/`modules/lifecycle` no diff). Veredito independente: **APROVADO**, sem achados
bloqueantes.
