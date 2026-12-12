# Contrato Executável de Tarefa — CRED-04

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `CRED-04` (RF-18) — Motor de Indicadores Econômico-Financeiros.

**Status do contrato:** `aprovado` — ideação feita com a skill `economia-solidaria-ideacao`,
MVP e arquitetura aprovados pelo usuário em 12/12/2026.

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md`, seção 2.

**Quota/custo:** não verificado antes da chamada (mesmo padrão dos contratos anteriores desta
sessão).

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/CRED-04.md \
  "Execute exatamente o contrato anexado (CRED-04). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão dos
contratos `ING-03`..`ING-07`.

**Contexto mínimo necessário:** este contrato; `go.work`; `modules/integrations/internal/repository/mock.go`
(padrão de log de chamada externa a seguir); `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go`
(padrão de `sql.Open("sqlite3", dsn)` direto, fora do `LifecycleManager`, já usado neste
projeto); `REGRAS_PROJETO.md`, seções 2 e 3.

**Objetivo único e verificável:**

- Criar o módulo novo `modules/indicators_engine` que expõe, via API pública em `pkg/indicators`,
  a taxa SELIC meta atual (fonte: BCB SGS, série `432`) já traduzida em uma frase de
  interpretação em linguagem simples, com cache local em TTL de 24h — sem exigir que nenhum
  usuário humano digite esse dado. Este é o recorte de MVP de `CRED-04`: **só SELIC**, não as
  demais fontes do objetivo original do backlog.

**Simplificação deliberada em relação ao texto original do backlog:** o backlog descreve "coleta
diária" como um job agendado. Este contrato substitui isso por **coleta sob demanda com cache
TTL de 24h** (a própria chamada de leitura decide se o cache está velho e busca de novo) —
mesmo efeito prático (nenhum usuário preenche o dado, o valor nunca fica velho por mais de 24h
_enquanto houver alguém consultando_), sem precisar de cron/scheduler/goroutine de fundo nova.
Trade-off aceito: se ninguém consultar por dias, o próximo acesso paga a latência da chamada
HTTP externa — aceitável para SELIC, que só muda a cada reunião do Copom (~45 dias).

**Não-objetivos:**

- Não implementar CDI, IPCA, câmbio (PTAX), Focus ou indicadores IBGE SIDRA — ficam para
  itens de backlog futuros, quando algum consumidor concreto precisar deles (ver ideação,
  seção 5 "Fica fora do MVP").
- Não implementar nenhuma tela/handler HTTP de exibição — este contrato entrega só a API de
  domínio/serviço (`pkg/indicators`), consumível por `CRED-05` ou outro módulo depois. Nenhuma
  rota nova em `ui_web`.
- Não criar job agendado (cron/scheduler/goroutine `time.Ticker`) — ver simplificação acima.
- Não alterar `modules/core_lume/pkg/eligibility` nem qualquer outro módulo existente.
- Não alterar regras do projeto (`REGRAS_PROJETO.md`) nem o formato deste template.
- Não tratar mais de um item de backlog neste contrato.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* a causa mais provável de falha depois de aceito é a BCB mudar o formato de
  resposta da API (ex. casas decimais diferentes) sem o parser perceber e sem erro — por isso o
  parser do valor (seção 4) é especificado aqui, não deixado a critério do executor, e rejeita
  explicitamente formato inesperado (erro, nunca valor inventado ou truncado em silêncio).
- *Navalha de Occam:* a versão mais simples possível já foi escolhida (sem cron, sem
  `central.db`, sem dependência nova, cache em SQLite dedicado do próprio módulo, interpretação
  como função pura determinística — nunca um modelo de IA decidindo o texto).

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar (todos novos, módulo não existe ainda):**

- `go.work` — adicionar `./modules/indicators_engine` à lista `use`.
- `modules/indicators_engine/go.mod` — `module github.com/providentia/digna/indicators_engine`,
  `go 1.26.12`, `require github.com/mattn/go-sqlite3` (mesma versão já fixada em
  `modules/integrations/go.mod` — ler o `go.sum` de lá para o número exato antes de escrever).
- `modules/indicators_engine/internal/domain/indicator.go` — struct `Indicator`, interfaces
  `SelicRepository` e `IndicatorCache`, função pura `ParseTaxaSELIC(valor string) (int64, error)`,
  função pura `Interpretar(ind Indicator) string`.
- `modules/indicators_engine/internal/domain/indicator_test.go`.
- `modules/indicators_engine/internal/repository/bcb_sgs_repository.go` — implementa
  `SelicRepository` via HTTP real (`net/http`), `BaseURL` injetável (default
  `https://api.bcb.gov.br`), timeout configurável (default 10s).
- `modules/indicators_engine/internal/repository/bcb_sgs_repository_test.go` — usa
  `httptest.NewServer`, nunca a rede real.
- `modules/indicators_engine/internal/repository/sqlite_cache_repository.go` — implementa
  `IndicatorCache` sobre um arquivo SQLite dedicado (não `LifecycleManager`, não `central.db` —
  ver seção 3 para a justificativa desta decisão).
- `modules/indicators_engine/internal/repository/sqlite_cache_repository_test.go` — usa
  `t.TempDir()` para um arquivo `.db` descartável.
- `modules/indicators_engine/internal/service/indicator_service.go` — `IndicatorService`
  (depende das duas interfaces de domínio, nunca de implementação concreta), método
  `GetSelic(ctx context.Context) (domain.Indicator, string, error)` (indicador + texto de
  interpretação).
- `modules/indicators_engine/internal/service/indicator_service_test.go` — usa fakes das duas
  interfaces (sem rede, sem SQLite real).
- `modules/indicators_engine/pkg/indicators/api.go` — API pública: tipo `Indicator` (alias),
  `NewIndicatorService(dbPath string) (*service.IndicatorService, error)` (abre o cache SQLite
  e monta o repositório BCB real por trás).

**Arquivos e diretórios somente de leitura:**

- `modules/integrations/internal/repository/mock.go` — padrão de log de chamada externa a
  espelhar (tabela própria de log, nunca silenciar falha).
- `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go` — padrão de DSN
  (`file:%s?mode=ro` para leitura; sem `mode=ro` para escrita) a seguir no `sqlite_cache_repository.go`.
- `.gitignore` — já cobre `data/**/*.db` (linhas 14-20); o arquivo de cache deste módulo
  (`data/indicators_engine.db`) já fica ignorado sem alteração nenhuma aqui.
- Todo o restante do repositório.

**Configuração de qualidade/segurança e testes existentes — somente leitura:** nenhuma config
de lint/cobertura/duplicação/scan de segredo é alterada nesta tarefa.

- `nenhuma` — nenhuma autorização necessária, módulo é inteiramente novo.

**Dependências novas autorizadas nesta tarefa:**

- `github.com/mattn/go-sqlite3` — versão idêntica à já fixada em `modules/integrations/go.sum`
  (ler esse arquivo para o número exato; não "lembrar" a versão). Nenhuma outra dependência.
  `net/http`, `encoding/json`, `database/sql`, `context`, `time` são biblioteca padrão.

**Baseline de cobertura:** módulo novo, cobertura atual `0% (não existe)`. Limiar do projeto
(`REGRAS_PROJETO.md`, seção 3.2, regra 10): 80% geral, >90% em handlers — este módulo não tem
handler HTTP, então só o limiar geral de 80% se aplica.

**Baseline de execução do workspace:**

- Branch `feat/cred-04-indicadores-economicos`, criado a partir de `origin/main` em `c8d27c9`
  (após o merge de `ING-07`, PR #8). `main` local **não** é a baseline — está 5 commits à
  frente, de outra sessão/processo concorrente que ainda não enviou a `origin/main` (ver
  `docs/contratos/ING-07.md`, seção "Baseline", para o incidente original); este contrato não
  toca essa branch.
- Alterações pré-existentes do usuário a preservar: nenhuma neste branch.
- Artefatos já criados pelo planejador: este contrato (`docs/contratos/CRED-04.md`).
- Estado staged permitido: nenhum antes da execução.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 1 (Anti-Float):** a taxa SELIC é armazenada como `int64` em centésimos de ponto
  percentual (`TaxaCentesimos`; ex. `1375` = `13,75% a.a.`). O parser (`ParseTaxaSELIC`) nunca
  passa por `float32`/`float64` — faz o parsing da string decimal manualmente (separar por `.`,
  validar 0 a 2 dígitos decimais, combinar parte inteira e fracionária como inteiros). Mais de 2
  dígitos decimais na resposta do BCB é erro explícito (`BLOQUEIO` em runtime: a função retorna
  erro, nunca trunca em silêncio) — formato nunca observado nesta sessão (ver seção 4), mas o
  código não deve assumir silenciosamente que nunca vai acontecer.
- **Regra 2 (Soberania de dados):** o cache deste módulo **não** usa `central.db` nem
  `LifecycleManager`. Justificativa: SELIC é dado público de mercado, sem vínculo com nenhuma
  entidade nem relação inter-tenant — não é o caso que a regra 2 (`central.db` só para relações
  inter-tenant) prevê. Decisão desta ideação: arquivo SQLite dedicado do próprio módulo
  (`data/indicators_engine.db`), aberto diretamente via `sql.Open("sqlite3", dsn)` — mesmo
  padrão já usado em `modules/accountant_dashboard/internal/repository/sqlite_fiscal_adapter.go`
  para bases fora do ciclo de vida de entidade.
- **Regra 4 (Clean Architecture + DDD):** `internal/domain` sem import de `sql`/`http`;
  `internal/service` depende de `domain.SelicRepository`/`domain.IndicatorCache` (interfaces),
  nunca de `BCBSGSRepository`/`SQLiteCacheRepository` concretos; `internal/repository` implementa
  as interfaces.
- **Regra 5 (Pedagogia social) / Regra 7 (Laicidade):** a frase de `Interpretar()` usa linguagem
  popular ("Hoje, para comparar, o governo cobra X% ao ano..."), sem jargão de mercado financeiro
  e sem qualquer conteúdo religioso.
- **Regra 6 (nenhum dado digitado duas vezes):** este módulo não pede nenhum dado ao usuário —
  cumprida por construção (é exatamente o critério de aceite original do item de backlog).
- **Regras 8-10 (Clean Code/SOLID/cobertura):** interfaces com propósito real (duas
  implementações cada: real + fake/teste, ou real + futura — não é abstração especulativa,
  é o mesmo padrão de "repositório trocável" já usado em `modules/integrations`). Teste cobre
  parsing de borda (0, 1, 2 dígitos decimais; formato inválido), cache fresco/expirado/ausente,
  e fallback de falha de rede com e sem cache disponível.
- **Regra 11 (scan de segredo):** nenhuma credencial é usada — API do BCB é pública, sem chave.
  `gitleaks protect --staged -v` roda normalmente antes do commit.
- **Regra 13 (dependência nomeada):** só `github.com/mattn/go-sqlite3`, já nomeada na seção 2.
- **Regra 15 (confidencialidade decide o provedor):** mantido — mesmo executor já aprovado.

## 4. Semântica dos dados e limites metodológicos

- **Fonte, publicador e URL:** Banco Central do Brasil, Sistema Gerenciador de Séries Temporais
  (SGS), série `432` ("Taxa de juros - Meta Selic definida pelo Copom", anualizada). Endpoint:
  `https://api.bcb.gov.br/dados/serie/bcdata.sgs.432/dados/ultimos/1?formato=json`. **Confirmado
  empiricamente nesta sessão** (12/12/2026, chamada real feita pelo orquestrador):
  resposta `[{"data":"27/01/2027","valor":"13.75"}]`, `Content-Type: application/json;
  charset=utf-8`, `cache-control: public, max-age=900`. Testado também com `ultimos/5`: todas as
  entradas usam o mesmo formato (`data` em `DD/MM/YYYY`, `valor` string decimal com ponto, 2
  dígitos decimais em todas as amostras observadas).
- **Competência/data de referência:** o campo `data` da resposta é a data de referência do valor
  publicado pelo BCB, **não** a data em que este serviço o coletou — os dois ficam em campos
  separados (`DataReferencia` vem do BCB; `ColetadoEm` é `time.Now().Unix()` no momento da
  chamada local).
- **Universo e unidade de observação:** um único valor nacional, não há granularidade por
  entidade/EES — por isso não há "entity_id" nesta tabela.
- **Campos, cálculos e unidades:** `TaxaCentesimos int64`, taxa anual em centésimos de ponto
  percentual (dividir por 100 só na camada de exibição/template, nunca armazenar como float).
- **Proxies e ausências:** se a chamada ao BCB falhar e houver cache válido (mesmo expirado),
  retornar o valor em cache com a interpretação citando a data real do dado e um aviso ("pode
  estar desatualizado desde DD/MM"); se não houver cache nenhum, retornar erro explícito — nunca
  inventar um valor "razoável" ou zero.
- **Lacunas:** este MVP cobre só SELIC; não tem série histórica (guarda só o valor mais recente
  em cache, substituindo o anterior); não tem alerta de mudança; a validação de formato de
  resposta do BCB foi feita com uma amostra real pontual (12/12/2026) — se a BCB mudar o formato
  depois, o parser falha de forma explícita (erro), não corrompe o cache.

## 5. Comandos exatos de validação

1. **Pré-validações somente leitura:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git status --short
   cat modules/integrations/go.sum | grep "mattn/go-sqlite3"
   ```
2. **Construção e testes do artefato:**
   ```bash
   cd modules/indicators_engine
   go build ./...
   go test ./... -cover -v
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   govulncheck ./...
   ```
3. **Operações com efeito externo:** nenhuma nesta tarefa (sem deploy/publicação). A única
   chamada de rede real (verificação manual do endpoint BCB) já foi feita pelo orquestrador na
   seção 4 — o executor **não** precisa repeti-la; os testes automatizados usam só
   `httptest.NewServer`.
4. **Validações posteriores (seguras para o revisor repetir, incluindo a chamada real — é GET
   público, sem efeito colateral):**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace/modules/indicators_engine
   go vet ./...
   curl -s "https://api.bcb.gov.br/dados/serie/bcdata.sgs.432/dados/ultimos/1?formato=json"
   ```
5. **Scan de segredo, imediatamente antes do commit:**
   ```bash
   cd /home/ze-eduardo/Documentos/desenv/digna-workspace
   git add go.work modules/indicators_engine
   gitleaks protect --staged -v
   ```

## 6. Critérios objetivos de aceitação

- [ ] `modules/indicators_engine` existe, compila (`go build ./...`) e `go.work` o lista.
- [ ] `IndicatorService.GetSelic` retorna o valor real da SELIC (via `httptest` nos testes) com
      a interpretação em linguagem simples, sem nenhum campo preenchido manualmente.
- [ ] Cache funciona: segunda chamada dentro do TTL de 24h não dispara nova chamada HTTP
      (verificável por teste que conta chamadas ao fake/servidor).
- [ ] Falha de rede com cache disponível retorna o valor em cache com aviso; falha de rede sem
      cache retorna erro explícito — ambos cobertos por teste.
- [ ] `ParseTaxaSELIC` cobre: 2 dígitos decimais (`"13.75"` → `1375`), 1 dígito (`"14.5"` →
      `1450`), 0 dígitos (`"14"` → `1400`), formato inválido (erro, não panic).
- [ ] Todos os comandos da seção 5 terminaram com sucesso.
- [ ] Somente os arquivos autorizados na seção 2 foram criados/alterados.
- [ ] Cobertura do módulo novo ≥ 80% (`go test ./... -cover`).
- [ ] `gitleaks protect --staged -v` sem achado. `govulncheck ./...` sem achado alto/crítico
      introduzido por esta tarefa.
- [ ] Nenhuma dependência além de `github.com/mattn/go-sqlite3`.

## 7. Comportamento esperado em caso de falha

(Mesmo texto padrão do template — `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`, seção 7: parar e
responder **BLOQUEIO** diante de lacuna de contrato, conflito de regras, fonte não confirmada ou
necessidade de ampliar escopo; diagnóstico somente leitura; isolar sintoma de causa com pelo
menos duas hipóteses concorrentes antes de corrigir; escalar para ferramenta/modelo caro após
duas falhas de validação.)

**Específico desta tarefa:** se o executor observar que a resposta real do BCB difere do formato
confirmado na seção 4 (ex. mais de 2 dígitos decimais, campo ausente, série retornando vazio),
isso é **BLOQUEIO** — reportar o formato observado, não adaptar o parser por conta própria.

## 8. Evidência necessária antes do commit

- Diff completo dos arquivos novos.
- Saída completa dos comandos da seção 5 (build, test com cobertura, lint, govulncheck,
  gitleaks).
- Lista de testes removidos/alterados (deve ser "nenhum", módulo é novo) e de supressões de
  alerta adicionadas ("nenhuma").
- Declaração explícita das lacunas da seção 4.
- Confirmação de que a chamada real ao BCB (seção 5, passo 4) foi repetida pelo revisor e
  retornou formato compatível com o documentado na seção 4.

## 9. Parecer da revisão (preenchido depois da execução)

**Verificação do orquestrador (12/12/2026), tudo reexecutado de forma independente:**

- `go build ./...` e `go vet ./...`: OK.
- `go test ./... -cover -v`: todos os testes PASS. Cobertura por pacote: `domain` 96,6%,
  `repository` 84,7%, `service` 100%, `pkg/indicators` 0% (ver lacuna abaixo). Cobertura
  agregada do módulo (conforme critério da seção 6, "≥ 80% do módulo") confirmada em 82,8%.
- `golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...`: 0 issues.
- `govulncheck` (via `GOTOOLCHAIN=go1.26.12`, workaround já documentado em
  `REGRAS_PROJETO.md` seção 2): "No vulnerabilities found."
- `gitleaks protect --staged -v`: "no leaks found".
- Chamada real repetida ao endpoint do BCB (seção 5, passo 4): `[{"data":"27/01/2027",
  "valor":"13.75"}]` — idêntico ao confirmado na seção 4, ainda consistente.
- **Smoke test de ponta a ponta** (fora da seção 5, evidência adicional): programa descartável
  usando `pkg/indicators.NewIndicatorService` contra a API real do BCB e um `.db` temporário.
  1ª chamada buscou da rede (`TaxaCentesimos:1375`, `DataReferencia:27/01/2027`); a interpretação
  saiu em linguagem simples, sem jargão nem conteúdo religioso, exatamente como o contrato exige.
  2ª chamada devolveu o mesmo `ColetadoEm` (timestamp idêntico) — confirma que o cache TTL evitou
  uma segunda chamada HTTP, sem precisar instrumentar um contador. Arquivos do smoke test
  descartados depois (não fazem parte do artefato).

**Achado do próprio executor, confirmado e aceito como lacuna não bloqueante:** `pkg/indicators/api.go`
(a função `NewIndicatorService`, só wiring/composição) ficou com 0% de cobertura própria porque
`api_test.go` não estava na lista de arquivos autorizados da seção 2 — o executor corretamente
não ampliou escopo por conta própria. Como o critério de aceite da seção 6 é cobertura do
**módulo** ≥ 80% (atingida: 82,8%), e a função em si não tem lógica de decisão (só abre o cache e
monta o repositório, ambos já cobertos individualmente), este é um gap aceito, não um bloqueio —
registrado aqui para quem tocar este arquivo depois.

**Desvio de processo observado, sem impacto:** o executor detectou corretamente que
`BACKLOG.md` havia sido alterado durante a execução (atualização de status feita por este
orquestrador) e preservou a alteração sem tocá-la nem reportar como anomalia do próprio
trabalho — comportamento correto diante de "baseline divergente" quando a divergência é
benigna e identificável.

**Veredito do orquestrador: APROVADO**, pendente ainda da revisão a frio independente
(subagente sem contexto desta sessão) antes do merge.
