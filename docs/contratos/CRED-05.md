# Contrato Executável de Tarefa — CRED-05

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `CRED-05` (RF-20) — Portal de Oportunidades (MVP, 3 programas).

**Status do contrato:** `aprovado` — ideação feita com a skill `economia-solidaria-ideacao`,
catálogo e recorte de MVP aprovados pelo usuário em 12/12/2026.

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md`, seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/CRED-05.md \
  "Execute exatamente o contrato anexado (CRED-05). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão dos
contratos anteriores.

**Contexto mínimo necessário:** este contrato; `modules/core_lume/pkg/eligibility/eligibility.go`
(tipo `EligibilityProfile`); `modules/indicators_engine/pkg/indicators/api.go` (tipo
`Indicator`, método `GetSelic`); `modules/ui_web/internal/handler/eligibility_handler.go` e
`eligibility_handler_test.go` (padrão de handler/teste a seguir); `modules/ui_web/main.go`
(wiring de handlers e `cfg.DataDir`); `modules/ui_web/pkg/config/config.go` (`DefaultDataDir`).

**Fonte dos dados do catálogo de programas (não inventar, confirmado antes deste contrato):**
`docs/02_product/01_requirements.md`, seção RF-20 — a origem documental deste item de backlog.

**Objetivo único e verificável:**

- Criar o módulo novo `modules/credit_portal`, que avalia o `EligibilityProfile` de uma
  entidade (`CRED-02`) contra as regras fixas dos 3 programas prioritários do MVP (Pronampe,
  Niterói Empreendedora, Acredita no Primeiro Passo), ranqueia os elegíveis por custo efetivo
  (usando a SELIC de `CRED-04` quando aplicável) e expõe um checklist estático de documentos —
  e integrar isso numa página nova em `ui_web` (`/opportunities`), para que a entidade descubra
  sua elegibilidade sem preencher nenhum formulário novo (critério de aceite original do
  backlog).

**Não-objetivos:**

- Não implementar alertas de prazo — nenhum dos 3 programas tem prazo de inscrição rotativo
  conhecido nesta pesquisa (ver seção 4); a funcionalidade fica sem uso real até `CRED-07`
  (monitoramento de DOU) existir.
- Não implementar verificação automática de certidão/documento via portal externo — é `CRED-06`.
  O checklist desta entrega é estático (dado fixo no catálogo), cruzado só com o que já está no
  perfil local — nunca busca nada em portal de terceiro.
- Não adicionar o link de navegação para `/opportunities` em nenhum template `*_simple.html`
  além de `dashboard_simple.html` (o hub principal). Os demais templates com nav completo
  (`cash_simple.html`, `governance_simple.html`, `legal_dossier_simple.html`,
  `members_simple.html`, `pdv_simple.html`, `supply_dashboard_simple.html`,
  `supply_stock_simple.html`) não são tocados nesta entrega — ajuste cosmético de navegação
  completa, deliberadamente fora de escopo; a entidade sempre alcança a página nova a partir do
  dashboard.
- `modules/credit_portal` não importa nenhum outro módulo Digna (nem `core_lume`, nem
  `indicators_engine`) — depende só de tipos próprios (`PerfilEntrada`, interface
  `SelicProvider`). Toda tradução entre `EligibilityProfile`/`indicators.IndicatorService` e os
  tipos deste módulo é feita em `modules/ui_web` (camada de integração), não dentro de
  `credit_portal` nem dentro de `indicators_engine`/`core_lume`.
- Não alterar `modules/core_lume`, `modules/indicators_engine` nem `REGRAS_PROJETO.md`.
- Não tratar mais de um item de backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* a causa mais provável de falha depois de aceito é um dado do catálogo
  (valor/taxa/elegibilidade de um dos 3 programas) estar errado ou desatualizado — por isso a
  seção 4 lista a fonte exata de cada campo e registra explicitamente as duas lacunas conhecidas
  (não inventa número para cobri-las).
- *Navalha de Occam:* catálogo de 3 programas como funções fixas (`avaliarPronampe`,
  `avaliarNiteroiEmpreendedora`, `avaliarAcreditaPrimeiroPasso`), não uma interface `Programa`
  genérica com registro dinâmico — não há necessidade real de adicionar um 4º programa em
  runtime nesta entrega; isso seria abstração especulativa (regra 8). Nenhuma tabela/banco novo:
  o módulo é só cálculo puro sobre dados já existentes (perfil + SELIC), sem persistência própria.

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar:**

- `go.work` — adicionar `./modules/credit_portal`.
- `modules/credit_portal/go.mod` — `module github.com/providentia/digna/credit_portal`,
  `go 1.26.12`, **sem nenhuma dependência** além da biblioteca padrão (ver não-objetivos).
- `modules/credit_portal/internal/domain/programa.go` — `PerfilEntrada` (struct de entrada
  própria do módulo: `TipoEntidade`, `FaturamentoAnualCentavos int64`, `Municipio string`,
  `InscritoCadUnico bool`, `SocioMulher bool`), `ResultadoMatch`, `ItemChecklist`, as três
  funções de avaliação (uma por programa), `AvaliarTodos(perfil PerfilEntrada, taxaSelicCentesimos *int64) []ResultadoMatch`,
  `Ranquear(resultados []ResultadoMatch) []ResultadoMatch` (elegíveis com custo calculável
  primeiro, crescente; elegíveis sem custo calculável depois; não elegíveis por último).
- `modules/credit_portal/internal/domain/programa_test.go`.
- `modules/credit_portal/pkg/creditportal/api.go` — API pública: tipos `PerfilEntrada`,
  `ResultadoMatch`, `ItemChecklist` (alias dos tipos de domínio), interface `SelicProvider`
  (`TaxaSELICCentesimos(ctx context.Context) (taxa int64, dataReferencia string, err error)`),
  `MatchingService` com construtor `NewMatchingService(selic SelicProvider) *MatchingService` e
  método `Match(ctx context.Context, perfil PerfilEntrada) ([]ResultadoMatch, error)` — chama
  `selic.TaxaSELICCentesimos` só se houver pelo menos um programa que precise da taxa; se a
  chamada falhar, os programas que dependem dela aparecem como elegíveis-sem-custo-calculável
  (nunca bloqueia o resultado inteiro por falha externa).
- `modules/credit_portal/pkg/creditportal/api_test.go` — cobre o construtor e o método `Match`
  com um fake de `SelicProvider` (sucesso e falha). **Lição do contrato `CRED-04`:** este arquivo
  está explicitamente autorizado aqui para não repetir a lacuna de cobertura 0% no wiring
  público.
- `modules/ui_web/internal/handler/opportunities_handler.go` — `OpportunitiesHandler`
  (`*BaseHandler` + `eligibilityService *eligibility.Service` + `matchingService *creditportal.MatchingService`),
  mesmo padrão de `eligibility_handler.go`: `NewOpportunitiesHandler(lm lifecycle.LifecycleManager, matchingService *creditportal.MatchingService) (*OpportunitiesHandler, error)`,
  `RegisterRoutes` registra só `GET /opportunities`. O handler lê o perfil via
  `eligibilityService.GetOrCreateProfile`, converte para `creditportal.PerfilEntrada` (mapeamento
  local, só aqui: `TipoEntidade` string direta, `FaturamentoAnualCentavos` = `FaturamentoAnual`,
  `Municipio` = `Municipio`, `InscritoCadUnico`, `SocioMulher` diretos), chama `matchingService.Match`,
  renderiza o template.
- `modules/ui_web/internal/handler/opportunities_handler_test.go` — mesmo padrão de
  `eligibility_handler_test.go`.
- `modules/ui_web/templates/opportunities_simple.html` — lista os `ResultadoMatch` ordenados,
  mostrando por programa: nome, elegível/não, lista literal de critérios atendidos/não
  atendidos, valor (texto fixo do catálogo), custo efetivo (ou "taxa não disponível" quando
  `CustoEfetivoCentesimos` for nulo), checklist de documentos (✓/pendente). Segue a mesma
  estrutura de cabeçalho/nav de `eligibility_simple.html` (`template.ParseFiles`, sem
  `ParseGlob`/`define` parcial — regra 3).

**Arquivos que o executor pode alterar (poucas linhas, pontos exatos):**

- `go.work` — adicionar `./modules/credit_portal` à lista `use` (ordem alfabética).
- `modules/ui_web/go.mod` / `modules/ui_web/go.sum` — adicionar `require`/`replace` para
  `github.com/providentia/digna/credit_portal => ../credit_portal` e
  `github.com/providentia/digna/indicators_engine => ../indicators_engine`, via `go mod tidy`
  (mesmo padrão já usado em `ING-04`).
- `modules/ui_web/main.go` — no bloco de criação de handlers (próximo a
  `NewEligibilityHandler`/`NewHelpHandler`, por volta das linhas 197-212): instanciar
  `indicators.NewIndicatorService(filepath.Join(filepath.Dir(cfg.DataDir), "indicators_engine.db"))`,
  envolver numa pequena struct local que implementa `creditportal.SelicProvider`
  (`TaxaSELICCentesimos` chama `IndicatorService.GetSelic` e devolve só `TaxaCentesimos` e
  `DataReferencia`), montar `creditportal.NewMatchingService(...)`, instanciar
  `handler.NewOpportunitiesHandler(lifecycleMgr, matchingService)` e chamar
  `opportunitiesHandler.RegisterRoutes(mux)` — mesmo padrão condicional de erro dos handlers
  vizinhos (logar e continuar, não abortar o servidor inteiro, se for esse o padrão observado
  nos handlers vizinhos; confirmar lendo o código real antes de replicar).
- `modules/ui_web/templates/dashboard_simple.html` — adicionar um único link de navegação para
  `/opportunities?entity_id={{.EntityID}}` no mesmo bloco de nav onde está o link de
  `/eligibility` (linha ~100), com rótulo em português popular (ex. "Oportunidades de Crédito"),
  sem jargão.
- `BACKLOG.md` — item `CRED-05` (atualização de status, feita pelo orquestrador; se aparecer
  modificado durante a execução, preservar sem tocar, mesmo comportamento já visto em `CRED-04`).

**Arquivos e diretórios somente de leitura:**

- `modules/core_lume/pkg/eligibility/eligibility.go` — tipo `EligibilityProfile` a consumir,
  nunca alterar.
- `modules/indicators_engine/pkg/indicators/api.go` — `IndicatorService.GetSelic` a consumir,
  nunca alterar.
- `modules/ui_web/internal/handler/eligibility_handler.go`, `help_handler.go` e seus `_test.go`
  — padrão de handler/teste a espelhar.
- `modules/ui_web/pkg/config/config.go` — só leitura de `cfg.DataDir`.
- Todo o restante do repositório.

**Configuração de qualidade/segurança e testes existentes — somente leitura:** nenhuma config
alterada nesta tarefa.

- `nenhuma`.

**Dependências novas autorizadas nesta tarefa:**

- `nenhuma` — `modules/credit_portal` não usa nenhuma dependência externa; `modules/ui_web`
  ganha dois `require`/`replace` locais (`credit_portal`, `indicators_engine`), que não são
  "dependência nova" no sentido da regra 13 (são módulos do próprio workspace, mesmo padrão já
  usado para todos os outros módulos locais).

**Baseline de cobertura:** `modules/credit_portal` é módulo novo, 0%. `modules/ui_web` já tem
cobertura existente — o código novo/alterado (handler + template) não pode regredir a cobertura
agregada atual do módulo.

**Baseline de execução do workspace:**

- Branch `feat/cred-05-portal-oportunidades`, criado a partir de `origin/main` em `5e6aaee`
  (após o merge de `CRED-04`, PR #9, e da correção de status, PR #10). `main` local pode estar
  divergente de `origin/main` por outra sessão/processo concorrente (mesmo padrão já visto em
  `ING-07`/`CRED-04`) — este contrato não toca a `main` local; se divergência for detectada,
  **BLOQUEIO**, reabrir a partir de `origin/main` diretamente, sem tocar a `main` local.
- Alterações pré-existentes do usuário a preservar: nenhuma neste branch.
- Artefatos já criados pelo planejador: este contrato (`docs/contratos/CRED-05.md`).
- Estado staged permitido: nenhum antes da execução.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 1 (Anti-Float):** `FaturamentoAnualCentavos`, `CustoEfetivoCentesimos` e todo valor
  monetário/percentual em `int64`. Nenhum cálculo usa `float32`/`float64`. A comparação "30% do
  faturamento" é `faturamento * 30 / 100` em inteiro, nunca `faturamento * 0.3`.
- **Regra 2 (Soberania de dados):** `credit_portal` não tem banco próprio nem usa
  `central.db`/`LifecycleManager` — é cálculo puro, sem persistência.
- **Regra 4 (Clean Architecture + DDD):** `credit_portal` não importa nenhum outro módulo Digna
  (ver seção 1, não-objetivos) — isolamento de contexto limitado mais estrito que o padrão usual
  do projeto (que já permite import direto de `pkg/` entre módulos), decisão desta ideação para
  manter o módulo de regras de crédito público testável sem nenhum mock de outro módulo.
  `internal/domain` sem import de `sql`/`http`.
- **Regra 5 (Pedagogia social) / Regra 7 (Laicidade):** o template usa linguagem popular
  ("Você já se qualifica para..."), nunca jargão de crédito/mercado financeiro hermético, nunca
  conteúdo religioso.
- **Regra 6 (nenhum dado digitado duas vezes):** o perfil usado no match é 100% reaproveitado de
  `CRED-02` — a tela não pede nenhum campo novo.
- **Regras 8-10 (Clean Code/SOLID/cobertura):** três funções de avaliação (uma por programa) em
  vez de uma interface `Programa` genérica — não é abstração especulativa por omissão, é decisão
  explícita (seção 1). Testes cobrem cada programa isoladamente (elegível, não elegível, cada
  critério individual) e o ranqueamento (elegível com custo < elegível sem custo < não elegível).
- **Regra 11 (scan de segredo):** nenhuma credencial nova.
- **Regra 13 (dependência nomeada):** nenhuma dependência externa nova (ver seção 2).
- **Regra 15 (confidencialidade decide o provedor):** mantido — mesmo executor já aprovado.
- **Antipadrão "template sem padrão de navegação" (seção 4 de `REGRAS_PROJETO.md`):**
  mitigado parcialmente por design — link adicionado só em `dashboard_simple.html` (hub
  principal), decisão de escopo explícita e registrada nos não-objetivos da seção 1, não uma
  omissão.

## 4. Semântica dos dados e limites metodológicos

**Catálogo de programas — fonte primária: `docs/02_product/01_requirements.md`, RF-20 (documento
de origem deste item de backlog). Pesquisa externa de 12/12/2026 usada só para cruzar/validar,
nunca para substituir a fonte primária sem confirmação.**

| Programa | Elegibilidade (regra avaliada) | Valor (texto fixo) | Custo efetivo | Fonte legal |
|---|---|---|---|---|
| Pronampe | `TipoEntidade` ∈ {`MEI`,`ME`,`EPP`} | "Até 30% do faturamento anual" (calculado: `FaturamentoAnualCentavos * 30 / 100`) | SELIC (via `CRED-04`) + até 6 pontos percentuais a.a. — **teto**, banco pode cobrar menos | Lei 13.999/2020, alterada pela MP 1.355/2026 |
| Niterói Empreendedora | `Municipio` igual (case-insensitive, com e sem acento) a "Niterói"/"Niteroi" | "Até R$ 200 mil" (texto fixo do RF-20) | 0% a.a. (juros zero) | Lei Municipal 3.973/2024, Decreto 223/2025 |
| Acredita no Primeiro Passo | `InscritoCadUnico` = true | "Cerca de R$ 6 mil (valor fixo do programa)" | **não calculável — lacuna, ver abaixo** | Lei 14.995/2024 |

Critério de prioridade, não de elegibilidade (não filtra, só marca `PrioridadeMulher` no
resultado): `SocioMulher` = true aumenta a prioridade em Pronampe e em Niterói Empreendedora
(RF-20 cita "foco em mulheres e jovens" para este último, mas o perfil não tem campo de idade —
não avaliar critério de idade, é lacuna registrada abaixo).

- **Competência/data de referência:** regras de elegibilidade e valores são os vigentes conforme
  as fontes legais acima na data deste contrato (12/12/2026) — mudança de lei/decreto não é
  detectada automaticamente por este módulo (catálogo é código, não dado dinâmico).
- **Universo e unidade de observação:** uma avaliação por entidade, sobre o perfil mais recente
  (`CRED-02`).
- **Lacunas (registradas aqui, não resolvidas por este contrato):**
  1. **Divergência de valor em Niterói Empreendedora:** o RF-20 (fonte primária deste backlog)
     diz "até R$ 200 mil"; pesquisa externa a editais/decretos municipais reais de 2025 encontrou
     "até R$ 21 mil para microempreendedores/autônomos/profissionais liberais" (o fundo total do
     programa é de R$ 200 milhões, não R$ 200 mil por entidade) — pode ser que R$ 200 mil valha
     para outro porte de empresa não encontrado nesta pesquisa, ou que o RF-20 esteja
     desatualizado. Este contrato usa o texto do RF-20 ("Até R$ 200 mil") como valor de exibição,
     mas o template deve mostrar uma nota explícita: "valor de referência, sujeito a confirmação
     junto ao edital vigente" — nunca apresentar como garantia.
  2. **Taxa do Acredita no Primeiro Passo:** não encontrada em nenhuma fonte confiável (nem
     governamental, nem de mercado) nesta pesquisa. `CustoEfetivoCentesimos` fica `nil` para este
     programa — o template mostra "taxa não disponível" em vez de inventar ou omitir o programa.
  3. Nenhum dos 3 programas tem prazo de inscrição rotativo conhecido — por isso "alertas de
     prazo" não está nesta entrega (ver seção 1, não-objetivos).

## 5. Comandos exatos de validação

1. **Pré-validações somente leitura:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git status --short
   cat modules/core_lume/pkg/eligibility/eligibility.go | head -30
   ```
2. **Construção e testes do artefato:**
   ```bash
   cd modules/credit_portal
   go build ./...
   go test ./... -cover -v
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   govulncheck ./...   # se falhar por toolchain, usar GOTOOLCHAIN=go1.26.12 (ver REGRAS_PROJETO.md seção 2)

   cd ../ui_web
   go mod tidy
   go build ./...
   go test ./... -cover -v
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```
3. **Operações com efeito externo:** nenhuma.
4. **Validações posteriores (seguras para o revisor repetir):**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   go vet ./modules/credit_portal/... ./modules/ui_web/...
   ```
5. **Scan de segredo, imediatamente antes do commit:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git add go.work modules/credit_portal modules/ui_web
   gitleaks protect --staged -v
   ```

## 6. Critérios objetivos de aceitação

- [ ] `modules/credit_portal` existe, compila, **não importa nenhum outro módulo Digna**
      (`grep -rn "providentia/digna" modules/credit_portal --include="*.go"` só mostra o próprio
      módulo).
- [ ] `MatchingService.Match` retorna os 3 programas com elegibilidade, critérios literais,
      custo efetivo quando calculável, ranqueados corretamente (elegível+custo <
      elegível+sem-custo < não-elegível).
- [ ] Falha do `SelicProvider` não derruba o resultado inteiro — Pronampe aparece
      elegível-sem-custo-calculável nesse caso, coberto por teste.
- [ ] `/opportunities` renderiza a página com os 3 programas para um perfil de teste, sem exigir
      nenhum campo novo do usuário.
- [ ] `pkg/creditportal/api.go` (incluindo o construtor) tem teste — sem repetir a lacuna de
      cobertura 0% aceita em `CRED-04`.
- [ ] Link de navegação para `/opportunities` presente em `dashboard_simple.html`; nenhum outro
      template alterado para isso (ver não-objetivos).
- [ ] Todos os comandos da seção 5 terminaram com sucesso em ambos os módulos
      (`credit_portal`, `ui_web`).
- [ ] Cobertura de `credit_portal` ≥ 80%; cobertura de `ui_web` não regride frente à baseline
      atual.
- [ ] `gitleaks protect --staged -v` sem achado. `govulncheck` sem achado alto/crítico
      introduzido por esta tarefa.
- [ ] As duas lacunas da seção 4 aparecem como texto explícito na UI (nunca silenciosas).

## 7. Comportamento esperado em caso de falha

(Mesmo texto padrão do template — `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`, seção 7.)

**Específico desta tarefa:** se o executor descobrir que `modules/ui_web/main.go` tem um padrão
de erro diferente do assumido na seção 2 (ex. aborta o servidor em vez de logar e continuar
quando um handler falha ao inicializar), seguir o padrão real observado no código, não o texto
deste contrato — e registrar a diferença na evidência (seção 8), não é **BLOQUEIO** por si só,
desde que o padrão seguido seja consistente com os handlers vizinhos.

## 8. Evidência necessária antes do commit

- Diff completo dos arquivos autorizados.
- Saída completa dos comandos da seção 5, para os dois módulos.
- Lista de testes removidos/alterados (deve ser "nenhum") e de supressões de alerta adicionadas
  ("nenhuma").
- Confirmação de que `credit_portal` não importa nenhum outro módulo Digna.
- Declaração explícita de que as duas lacunas da seção 4 aparecem como texto na UI.
- Captura de tela ou HTML renderizado da página `/opportunities` com um perfil de teste (ao
  menos um elegível e um não elegível entre os 3), para o revisor conferir visualmente a
  linguagem popular e a ausência de jargão/score opaco.

## 9. Parecer da revisão (preenchido depois da execução)

**Verificação do orquestrador (12/12/2026), tudo reexecutado de forma independente:**

- `modules/credit_portal`: `go build ./...` OK; `go test ./... -cover -v`: todos PASS,
  `internal/domain` 98,2%, `pkg/creditportal` 100% — sem a lacuna de cobertura 0% aceita em
  `CRED-04` se repetir. Confirmado por `grep` que o módulo **não importa nenhum outro módulo
  Digna** (isolamento total, conforme seção 1).
- `modules/ui_web`: `go build ./...` OK; `go test ./... -cover`: os 15 testes E2E que falham são
  exatamente os mesmos, nome por nome, que falham numa baseline limpa em `origin/main` (o próprio
  executor provou isso com um `git worktree` separado e `diff` de saída — reproduzido e confirmado
  por mim); cobertura do pacote `internal/handler` ficou em 18,1%; a revisão a frio (seção abaixo) mediu a
  baseline real de `origin/main` em 17,0% (não 18,1% como eu havia registrado por engano aqui) —
  ou seja, o PR **melhorou** a cobertura (17,0%→18,1%), não ficou "idêntica". Ainda assim: o
  executor detectou e corrigiu, por iniciativa própria, uma regressão intermediária de
  18,1%→17,0% durante a própria execução, antes de qualquer verificação externa.
- **Achado da minha própria verificação, não reportado pelo executor:** `golangci-lint
  --new-from-rev=origin/main` em `ui_web` apontava 1 issue (`errcheck`,
  `opportunities_handler.go:107`, erro de `tmpl.Execute` não verificado) — devolvi ao executor com
  o padrão exato já dominante no projeto (`accountant_handler.go`, `supply_handler.go` etc.);
  corrigido em um único ciclo, confirmado por mim depois: `golangci-lint` 0 issues, teste do
  pacote ainda passa, cobertura intacta (18,1%).
- `govulncheck` (via `GOTOOLCHAIN=go1.26.12`): "No vulnerabilities found" nos dois módulos.
- `gitleaks detect --no-git`: "no leaks found".
- Confirmado por leitura de código que as duas lacunas da seção 4 aparecem como texto explícito
  na UI: `domain.go` tem a `Nota` "Valor de referência, sujeito a confirmação..." para Niterói
  Empreendedora; `custoExibicao()` no handler resolve o custo nulo do Acredita no Primeiro Passo
  para "taxa não disponível" — nunca um número inventado.
- Confirmado que `checklist de documentos` foi implementado para os 3 programas
  (`ItemChecklist`, renderizado no template) — não ficou de fora por engano.
- Wiring em `main.go` segue exatamente o design do contrato: `selicProviderAdapter` definido em
  `ui_web` (não em `credit_portal` nem em `indicators_engine`), com fallback gracioso (não
  derruba o servidor) se a criação do serviço de indicadores falhar.
- Link de navegação adicionado só em `dashboard_simple.html` ("Oportunidades de Crédito"),
  nenhum outro template tocado — conforme os não-objetivos.

**Veredito do orquestrador: APROVADO.**

**Revisão a frio independente (agente novo, sem contexto desta sessão), 12/12/2026:**

**Veredito: APROVADO.** Reexecutou por conta própria build/teste/cobertura/lint/gitleaks dos
dois módulos, confirmou isolamento de `credit_portal`, ausência de dependência nova, Anti-Float,
ranqueamento com caso de empate testado, e as duas lacunas de dado aparecendo como texto
explícito na UI renderizada. `govulncheck` local falhou por limitação de toolchain já conhecida
(`REGRAS_PROJETO.md`, seção 2 — ferramenta local compilada com Go mais antigo que o exigido pela
stdlib do projeto); confiou no job `dependency-audit` da CI real do PR, que passou.

Achados, todos **nit**, nenhum crítico/importante:
1. `go.work`: `./modules/credit_portal` estava fora de ordem alfabética (entre `cash_flow` e
   `core_lume`, deveria vir depois) — **corrigido** pelo orquestrador após a revisão.
2. Esta seção 9 (preenchida pelo orquestrador) registrava a baseline de cobertura de
   `internal/handler` como 18,1% "idêntica" à de `origin/main`; a baseline real medida pelo
   revisor é 17,0% — o PR na verdade **melhorou** a cobertura, não ficou igual. **Corrigido** o
   texto desta seção acima.
3. Pequena duplicação entre `formatarTaxa` (`credit_portal`) e `formatarTaxaAoAno`
   (`ui_web`) — consequência direta do isolamento de módulo exigido pelo contrato, não
   descuido; abaixo do limiar do detector de duplicação. Aceito sem ação.

Merge liberado: veredito final **APROVADO**, sem ressalva pendente.
