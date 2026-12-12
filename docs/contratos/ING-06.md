# Contrato Executável de Tarefa — ING-06

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`. Achado durante a execução
> de `ING-03` (não pelo executor — por este orquestrador, investigando por que a suíte completa
> de `ui_web` continuava com `panic: test timed out after 10m0s` mesmo depois do fix do panic de
> rota).

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-06`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 ("Corrigir ING-06 agora
também, antes de fechar ING-03").

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md` seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-06.md \
  "Execute exatamente o contrato anexado (ING-06). Pare se a baseline ou o escopo divergirem."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão anterior.
Dado que este contrato toca um bug de **concorrência** (deadlock), o revisor deve prestar
atenção especial em: (a) se a correção não introduz uma nova janela de corrida (ex. checar
`m.centralDB` duas vezes sem lock entre elas), (b) se o teste novo realmente provaria o bug
antes do fix (reverter o fix mentalmente e confirmar que o teste travaria/falharia).

**Contexto mínimo necessário:** `modules/lifecycle/pkg/lifecycle/sqlite.go` (arquivo inteiro,
413 linhas — já lido por completo por este orquestrador antes de escrever este contrato),
`modules/lifecycle/manager_test.go` (padrão de teste existente para `SQLiteManager`).

**Causa raiz, já reproduzida (não é hipótese):**

```
goroutine 9 [sync.RWMutex.RLock]:
sync.(*RWMutex).RLock(...)
lifecycle.(*SQLiteManager).GetCentralConnection(...)   sqlite.go:135
lifecycle.(*SQLiteManager).getAccountantLinkService(...) sqlite.go:280
lifecycle.(*SQLiteManager).CreateLink(...)             sqlite.go:313
```

`getAccountantLinkService` (`sqlite.go:262-291`) adquire `m.mu.Lock()` (escrita, linha 271) e,
ainda com ele preso, chama o método público `m.GetCentralConnection()` (linha 280), que por sua
vez tenta `m.mu.RLock()` (leitura, linha 135) **no mesmo `*SQLiteManager`**. `sync.RWMutex` do Go
não é reentrante: uma goroutine que já tem o lock de escrita trava para sempre ao tentar também
o de leitura no mesmo mutex — autodeadlock.

Isso só acontece na **primeira** chamada a qualquer um dos 9 métodos que passam por
`getAccountantLinkService()` (`GetValidEnterprisesForAccountant`, `ValidateAccountantAccess`,
`CreateLink`, `DeactivateLink`, `ReactivateLink`, `GetValidDateRange`, `GetActiveAccountant`,
`GetEnterpriseLinks`, `GetAccountantLinks`) feita num `SQLiteManager` cujo
`accountantLinkService` ainda é `nil` — chamadas seguintes no mesmo processo usam o caminho
rápido só com `RLock` e não travam. Confirmado por `git blame`: bug existe desde o commit
`12d4716` (RF-12, 11/03/2026) — pré-existente, não introduzido por nenhuma mudança desta
migração. Confirmado também, por leitura de `sqlite.go` inteiro, que **nenhum outro método** do
arquivo tem esse padrão (`GetConnection`/`GetCentralConnection`/`CloseConnection`/`CloseAll` só
adquirem o próprio lock, nunca chamam um método público que adquire o mesmo lock de novo).

**Risco real:** não é só um problema de teste. É o mesmo caminho de código usado em produção
pelo fluxo RF-12 (vínculo contábil). Se a primeira chamada real a qualquer rota desse fluxo
acontecer antes de `accountantLinkService` já estar inicializado por outra via, a requisição
trava para sempre.

**Objetivo único e verificável:** eliminar o self-deadlock, sem mudar o comportamento observável
de nenhum método (mesmos retornos, mesmos erros, mesma concorrência seria para chamadas
concorrentes legítimas — só remover a tentativa de double-lock pela mesma goroutine).

**Não-objetivos:**

- Não mudar a interface pública de `SQLiteManager`/`LifecycleManager`/`AccountantLinkService` —
  é um fix interno de locking, nenhuma assinatura muda.
- Não adicionar lock novo nem trocar `sync.RWMutex` por outro mecanismo — o padrão
  double-checked-locking já usado em `GetConnection`/`GetCentralConnection` está correto; o
  problema é só `getAccountantLinkService` reusar o método público errado enquanto já está
  travado.
- Não tratar `ING-03`/`ING-04`/`ING-05` neste contrato (um contrato, um item) — `ING-03` já está
  corrigido (panic de rota), só não foi fechado/mergeado ainda porque esperava este achado.
- Não investigar se existe padrão parecido em outros `*Manager`/arquivos do projeto — fora de
  escopo; se o revisor ou o executor encontrar um caso análogo em outro arquivo, registrar como
  achado novo, não corrigir aqui.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — o teste novo não reproduzir o
  deadlock de forma confiável (timing-dependente). Mitigação: o teste deve rodar a chamada que
  dispara o caminho lento (`CreateLink` num `SQLiteManager` fresco, nunca usado) numa goroutine
  separada com `select`+`time.After` de poucos segundos, falhando com mensagem clara em vez de
  travar o binário inteiro de teste se o bug reaparecer — isso também garante que, se o fix for
  revertido, o teste **falha rápido e explicitamente**, não trava a suíte inteira por 10 minutos
  como aconteceu com `TestRF12_Integration`.
- *Navalha de Occam:* extrair só a parte de `GetCentralConnection` que efetivamente abre/
  reaproveita a conexão (depois do `m.mu.Lock()`) para um método privado que **não** adquire
  lock nenhum (assume que o chamador já o tem), e fazer `GetCentralConnection` (que adquire o
  lock) e `getAccountantLinkService` (que já o tem) chamarem esse mesmo método privado. Não
  reescrever a lógica de abertura de conexão/migração — só mover o corpo, sem alterar o que ele
  faz.

## 2. Arquivos prováveis de alteração

**Pode alterar (autorização nominal, motivo: é o próprio objetivo de `ING-06` — corrigir um
deadlock real pré-existente; regra 14 não se aplica aqui, é código de produção, não teste):**

- `modules/lifecycle/pkg/lifecycle/sqlite.go` — extrair o corpo de `GetCentralConnection`
  (linhas 145-183, a parte que roda depois de `m.mu.Lock()`) para um novo método privado, por
  exemplo `openCentralConnectionLocked() (*sql.DB, error)`, que **não** adquire nenhum lock
  (pressupõe que o chamador já tem `m.mu` travado, de leitura ou escrita — na prática só é
  chamado com o de escrita). `GetCentralConnection()` passa a: tentar o caminho rápido com
  `RLock` (sem mudar), e no caminho lento, adquirir `m.mu.Lock()` e chamar
  `openCentralConnectionLocked()`. `getAccountantLinkService()` passa a chamar
  `m.openCentralConnectionLocked()` diretamente (linha 280), em vez do método público
  `GetCentralConnection()` — já está com o lock de escrita preso nesse ponto, não precisa (e não
  pode) adquirir de novo.

**Pode criar:**

- Teste novo em `modules/lifecycle/manager_test.go` (mesmo pacote `lifecycle_test`, mesmo
  padrão dos testes existentes no arquivo) cobrindo o roundtrip: `SQLiteManagerWithDataDir`
  fresco (nunca usado) → primeira chamada a `CreateLink` (ou qualquer um dos 9 métodos) não
  trava, dentro de um timeout curto (ex. 5s) verificado via goroutine+`select`, não só pelo
  timeout global do `go test`.

**Somente leitura:** qualquer outro arquivo de `modules/lifecycle`; `modules/ui_web/**`
(inclusive `e2e_rf12_accountant_link_test.go`, já corrigido por `ING-03` — não re-tocar);
`.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`.

**Dependências novas autorizadas:** nenhuma.

**Baseline:** `main` em `8905f63`. `ING-03` está corrigido no working tree local (branch a ser
criada), mas ainda não commitado/mergeado — este contrato assume a correção de `ING-03`
(`modules/ui_web/e2e_rf12_accountant_link_test.go`) presente, mas **não a toca**.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 8** (sem abstração especulativa): o método privado novo não deve virar uma interface
  nem ganhar parâmetros que ninguém pediu — é exatamente o corpo que já existe, movido.
- **Regra 9** (lint): `golangci-lint run --new-from-rev=origin/main` sobre o arquivo alterado.
- **Regra 10** (cobertura proporcional ao risco): este é um bug de concorrência real em produção
  — o teste novo é obrigatório, não opcional, e deve ser capaz de detectar a regressão
  (verificado pelo revisor revertendo o fix mentalmente).
- **Regra 11** (segredo): `gitleaks protect --staged -v` antes do commit.
- **Regra 14**: não aplicável a este contrato (nenhum teste existente é alterado, só criado um
  novo).

## 4. Semântica dos dados

Não aplicável — mudança é de controle de concorrência interno, nenhum dado persistido ou schema
envolvido.

## 5. Comandos exatos de validação

1. **Pré-validação (confirma o bug antes da correção):**
   ```bash
   cd modules/lifecycle
   go build ./...
   # roda SÓ o teste novo que ainda não existe — pular esta etapa não é possível antes de
   # escrever o teste; escrever o teste PRIMEIRO, confirmar que ele falha/trava contra o código
   # atual (sem a correção), só então aplicar a correção em sqlite.go.
   ```
2. **Construção e teste, depois da correção:**
   ```bash
   cd modules/lifecycle
   go build ./...
   go test ./... -timeout 30s -v 2>&1 | tail -60
   # esperado: 100% verde, incluindo o teste novo, sem travar
   ```
3. **Confirmar que nada mais quebrou no resto do workspace:**
   ```bash
   cd ../ui_web && go build ./... && go test -run "TestRF12_Integration|TestE2E_RF12_AccountantLink" -timeout 30s -v ./... 2>&1 | tail -40
   # esperado: TestRF12_Integration passa (sem timeout); TestE2E_RF12_AccountantLink falha só
   # por driver Playwright ausente (mesma causa das outras 4)
   ```
4. **Efeito externo:** nenhum.
5. **Validações posteriores:** abrir PR, confirmar CI real.
6. **Repetível pelo revisor:**
   ```bash
   cd modules/lifecycle && go test ./... -timeout 30s
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [ ] `getAccountantLinkService` não chama mais nenhum método público que adquira `m.mu` —
      chama um helper privado sem lock próprio.
- [ ] Teste novo em `modules/lifecycle/manager_test.go` prova o roundtrip (primeira chamada a um
      método de `AccountantLinkService` num `SQLiteManager` fresco não trava, com timeout
      explícito curto, não só o timeout global do `go test`).
- [ ] `go test ./...` em `modules/lifecycle`, com `-timeout 30s`: 100% verde.
- [ ] `TestRF12_Integration` (em `modules/ui_web`) passa sem timeout.
- [ ] Nenhum outro arquivo além de `sqlite.go` (produção) e `manager_test.go` (teste novo) no
      diff.
- [ ] `golangci-lint run --new-from-rev=origin/main` — 0 achados novos.
- [ ] `gitleaks protect --staged -v` — sem achado.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: o teste novo não conseguir reproduzir o deadlock de forma
confiável contra o código sem a correção (sinal de que a causa raiz entendida está incompleta);
ou se a correção exigir mudar a assinatura de algum método público (sinal de que o escopo
cresceu); ou se for encontrado outro método com o mesmo padrão de double-lock em `sqlite.go` (a
investigação da seção 1 já confirmou que não há outro — se o executor achar um, é sinal de
discordância com esta investigação, parar e reportar, não corrigir por conta própria).

## 8. Evidência necessária antes do commit

- Diff dos 2 arquivos alterados/criados.
- Prova de que o teste novo falha/trava contra o código **sem** a correção (ex. rodar com
  `git stash` temporário do fix, só o teste, mostrando o timeout disparar) — evidência de que o
  teste realmente prova o bug, não só "passa por acaso".
- Saída de `go test ./...` (com `-timeout 30s`) depois da correção, em `modules/lifecycle` e a
  confirmação de `TestRF12_Integration` em `modules/ui_web`.
- Link do run de CI real.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

**Execução:** OpenCode/`opencode-go/glm-5.3-flash`. Commit `efbd985`, branch
`fix/ing-06-self-deadlock`, [PR #4](https://github.com/jeacarvalho/digna-workspace/pull/4).

**Diff:** exatamente os 2 arquivos autorizados —
`modules/lifecycle/pkg/lifecycle/sqlite.go` (corpo pós-lock de `GetCentralConnection` extraído
para `openCentralConnectionLocked()`, sem lock próprio; `getAccountantLinkService` chama esse
helper em vez do método público) e `modules/lifecycle/manager_test.go` (teste novo
`TestSQLiteManager_FirstAccountantLinkCallDoesNotDeadlock`). Nenhuma assinatura pública mudou.

**Verificação independente deste orquestrador (não só a do executor):**
- Diff lido linha a linha — fix é exatamente a navalha de Occam prescrita (corpo movido, zero
  lógica alterada).
- `go test ./... -timeout 30s -v` em `modules/lifecycle`: 100% verde (todos os pacotes,
  incluído o teste novo, 0,11s).
- `go test -run TestRF12_Integration -v -timeout 15s ./...` em `modules/ui_web`: já não trava
  (0,12s; antes 10 min + panic de timeout). `Criar_e_listar_vínculos` passa;
  `Testar_filtro_temporal` falha — confirmado, por leitura direta do código-fonte do teste
  (`e2e_rf12_accountant_link_test.go:298-299`, janela fixa `time.Date(2024, ...)`), ser bug
  pré-existente e latente do próprio teste (não deste contrato, não regressão) — registrado
  como `ING-07`.
- `golangci-lint run --new-from-rev=origin/main`: 0 achados novos.
- `gitleaks protect --staged -v`: sem achados.
- Diff contém somente os 2 arquivos autorizados — confirmado.

**Divergência em relação à seção 6:** o critério "`TestRF12_Integration` passa sem timeout" foi
satisfeito (não trava mais); o teste ainda não passa 100% por causa do bug pré-existente e fora
de escopo agora registrado como `ING-07` — não é uma falha deste contrato.

**Observação de processo (não de código):** o executor, além de aplicar e validar a correção,
tomou a iniciativa de também commitar, dar push, abrir o PR e disparar sua própria revisão a
frio interna — passos que nos contratos anteriores desta sessão (`ING-00`, `ING-01`, `GOV-01`)
foram feitos pelo orquestrador depois da validação do executor. O resultado (commit, diff, PR)
foi então verificado de forma independente por este orquestrador do mesmo jeito, então não há
perda de rigor, mas vale registrar: o comando de acionamento usado não instrui explicitamente o
executor a parar antes do commit, diferente do padrão desejado — ajustar o template de prompt de
acionamento em contratos futuros para deixar isso explícito.

**Veredito: APROVADO.** Deadlock real, pré-existente e severo (afetava qualquer primeiro uso de
RF-12 em produção) eliminado de forma mínima e correta, com teste de regressão que prova o bug
antes e depois do fix. Achado novo (`ING-07`) corretamente identificado como fora de escopo e
registrado, não absorvido nem mascarado.

**Confirmação por agente revisor independente (sem contexto desta sessão), PR #4:** leu
`sqlite.go` inteiro (424 linhas), confirmou que `openCentralConnectionLocked()` não adquire
lock, que o double-checked-locking de `GetCentralConnection` permanece correto e que nenhum
outro método do arquivo compartilha o padrão de bug. **Reverteu manualmente o fix, confirmou que
o teste novo falha em exatos 5,00s com a mensagem do deadlock, restaurou o código e confirmou que
volta a passar** — prova empírica independente de que o teste pega a regressão. Confirmou
`TestRF12_Integration` sem timeout e a causa exata da falha do subteste `Testar_filtro_temporal`
(`ING-07`, não é regressão nova). Lint e `gitleaks` sem achados. Escopo do diff exatamente os 4
arquivos esperados. Veredito independente: **APROVADO**, sem ressalvas.
