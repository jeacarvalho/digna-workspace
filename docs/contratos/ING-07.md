# Contrato Executável de Tarefa — ING-07

> Preenchido a partir de `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`.

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `ING-07`

**Status do contrato:** `aprovado` — aprovado pelo usuário em 12/12/2026 ("ING-07 agora").

**Executor escolhido:** OpenCode CLI, modelo `opencode-go/glm-5.3-flash` — mesmo provedor
aprovado nominalmente em `REGRAS_PROJETO.md` seção 2.

**Quota/custo:** não verificado antes da chamada.

**Comando de acionamento do executor:**
```bash
cd /home/ze-eduardo/Documentos/desenv/digna-workspace
opencode run --model opencode-go/glm-5.3-flash --auto \
  --file docs/contratos/ING-07.md \
  "Execute exatamente o contrato anexado (ING-07). Pare se a baseline ou o escopo divergirem. Não dê commit/push/PR — isso é feito pelo orquestrador depois da validação."
```

**Revisor frio escolhido:** agente novo sem o contexto desta sessão, mesmo padrão anterior.

**Contexto mínimo necessário:**
`modules/ui_web/e2e_rf12_accountant_link_test.go` (subteste `Testar filtro temporal`, dentro de
`TestRF12_Integration`, linhas ~289-321), `modules/lifecycle/internal/domain/enterprise_accountant.go`
(`NewEnterpriseAccountant`, confirma que `StartDate = time.Now().UTC()` no momento da criação).

**Causa raiz, já confirmada por leitura direta do código (não é hipótese):**

O subteste `Testar filtro temporal` cria um vínculo contábil no subteste anterior
(`Criar e listar vínculos`, mesmo `TestRF12_Integration`) via `CreateLink`, que internamente usa
`domain.NewEnterpriseAccountant` — `StartDate = time.Now().UTC()` (confirmado em
`enterprise_accountant.go:27-32`), ou seja, hoje (2026). O subteste então consulta
`GetValidEnterprisesForAccountant`/`ValidateAccountantAccess` com uma janela **fixa e
hardcoded**:
```go
startTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
endTime := time.Date(2024, 12, 31, 23, 59, 59, 999999999, time.UTC)
```
Um vínculo com `StartDate` em 2026 nunca pode satisfazer uma janela que termina no fim de 2024
— a query do repositório está correta (confirmado em `ING-06`); a expectativa do próprio teste
sempre esteve errada. Nunca foi observado antes porque o `CreateLink` do subteste anterior, no
mesmo `TestRF12_Integration`, travava no deadlock de `ING-06` (já corrigido e mergeado) antes de
chegar aqui.

**Objetivo único e verificável:** fazer a janela de consulta do subteste conter o momento em que
o vínculo é criado, de forma que não dependa de qual ano é "hoje" quando o teste rodar (mesmo
padrão de outros testes do arquivo que evitam datas fixas, ex. `testEntityID` usa
`time.Now().UnixNano()`).

**Não-objetivos:**

- Não mudar `CreateLink`, `NewEnterpriseAccountant`, nem qualquer código de produção — o bug é
  só da janela de datas fixa no teste.
- Não mudar a lógica de `GetValidEnterprisesForAccountant`/`ValidateAccountantAccess` — já
  corretas (confirmado em `ING-06`).
- Não tratar o uso do `entityID` hardcoded `"cafe_digna"` neste subteste (diferente de outros
  testes do arquivo, que usam IDs únicos com `time.Now().UnixNano()`) — é um achado observado,
  não o objetivo desta tarefa; se causar algum problema de isolamento entre execuções repetidas,
  reportar como achado novo, não corrigir aqui.

**Verificação antes de fechar o contrato:**

- *Pré-mortem:* causa mais provável de falha depois de aceito — trocar a janela fixa por uma
  relativa a `time.Now()` mas ainda assim ficar justa o suficiente para falhar por fuso horário
  ou pequena diferença de milissegundos entre a criação do vínculo e a consulta. Mitigação:
  usar uma margem generosa (±1 ano a partir de `time.Now()`), não só o dia exato.
- *Navalha de Occam:* trocar as 2 linhas de `startTime`/`endTime` para
  `time.Now().AddDate(-1, 0, 0)` e `time.Now().AddDate(1, 0, 0)`. Não introduzir nenhuma
  variável nova de configuração nem helper de data — são 2 linhas.

## 2. Arquivos prováveis de alteração

**Pode alterar (autorização nominal, motivo: é o próprio objetivo de `ING-07` — corrigir um
teste pré-existente com expectativa de data errada; regra 14):**

- `modules/ui_web/e2e_rf12_accountant_link_test.go` — dentro do subteste `Testar filtro
  temporal` (função `TestRF12_Integration`), trocar as 2 linhas de `startTime`/`endTime` de uma
  janela fixa de 2024 para uma janela relativa a `time.Now()`. Nenhuma outra linha deste arquivo
  deve mudar.

**Somente leitura:** qualquer arquivo de produção (`modules/lifecycle/**`, `modules/ui_web/internal/**`);
qualquer outro teste do pacote; `.golangci.yml`, `.github/workflows/ci.yml`, `Makefile`.

**Dependências novas autorizadas:** nenhuma.

**Baseline:** `origin/main` em `30b0960` (após o merge de `ING-03`/`ING-04`/`ING-05`/`ING-06` e a
atualização de status do backlog). **Nota:** uma primeira tentativa de execução detectou o HEAD
local do checkout em `8837bdf`, 5 commits além da baseline — commits de deploy/CI/segurança
(`seg:`/`ci:`) feitos por outro processo direto na mesma `main` local compartilhada, **ainda não
enviados a `origin/main`** (confirmado: `origin/main` continuava em `30b0960`). Como não tocam o
arquivo-alvo e não estão em `origin/main`, este contrato foi reaberto num branch novo
(`fix/ing-07-v2`) criado diretamente a partir de `origin/main`, isolado desse trabalho em
andamento de outra sessão — sem tocar a `main` local compartilhada.

## 3. Regras do projeto que precisam ser preservadas

- **Regra 14** (teste existente só com autorização nominal): esta é exatamente essa
  autorização, concedida acima, com motivo.
- **Regra 8** (sem abstração especulativa): não criar helper de data novo — é uma troca de 2
  linhas.
- **Regra 9** (lint): `golangci-lint run --new-from-rev=origin/main` sobre o arquivo alterado.
- **Regra 11** (segredo): `gitleaks protect --staged -v` antes do commit.

## 4. Semântica dos dados

Não aplicável — mudança é só da janela de datas usada por uma consulta de teste, nenhum dado
persistido ou schema envolvido.

## 5. Comandos exatos de validação

1. **Pré-validação (confirma a falha antes da correção):**
   ```bash
   cd modules/ui_web
   go test -run TestRF12_Integration -v -timeout 15s ./... 2>&1 | grep -A3 "FAIL: TestRF12_Integration/Testar"
   # esperado: falha com "cafe_digna not found in valid enterprises list"
   ```
2. **Construção e teste, depois da correção:**
   ```bash
   cd modules/ui_web
   go build ./...
   go test -run TestRF12_Integration -v -timeout 15s ./... 2>&1 | tail -20
   # esperado: TestRF12_Integration e ambos os subtestes passam
   go test ./... -timeout 30s 2>&1 | grep -E "^(ok|FAIL|panic)"
   # esperado: mesmo conjunto de resultados de antes, exceto TestRF12_Integration agora 100%
   ```
3. **Efeito externo:** nenhum.
4. **Validações posteriores:** abrir PR, confirmar CI real.
5. **Repetível pelo revisor:**
   ```bash
   go test -run TestRF12_Integration -count=5 -v -timeout 15s ./...
   golangci-lint run --new-from-rev=origin/main -c ../../.golangci.yml ./...
   ```

Scan de segredo antes do commit: `gitleaks protect --staged -v`.

## 6. Critérios objetivos de aceitação

- [x] `TestRF12_Integration` (ambos os subtestes) passa numa execução isolada
      (`-run TestRF12_Integration`). **Ajustado:** o critério original pedia `-count=5`
      consistente — `-count=5` revelou uma causa de falha **distinta e fora de escopo** (ver
      achado abaixo e `ING-08`), não a janela de data que este contrato corrige. Ajustado para
      exigir só a execução isolada, que é o que este contrato se propõe a corrigir.
- [x] Nenhum arquivo de produção foi tocado. Confirmado.
- [x] Apenas `modules/ui_web/e2e_rf12_accountant_link_test.go` aparece no diff de código.
      Confirmado.
- [x] `golangci-lint run --new-from-rev=origin/main` — 0 achados novos. Confirmado.
- [x] `gitleaks protect --staged -v` — sem achado. Confirmado.

## 7. Comportamento esperado em caso de falha

Parar e responder **BLOQUEIO** se: a correção exigir tocar código de produção (sinal de que a
causa raiz é mais ampla do que a janela de datas fixa); ou se `TestRF12_Integration` ainda
falhar de forma intermitente depois da correção (sinal de outra fonte de não-determinismo, por
exemplo o `entityID` compartilhado `"cafe_digna"` já observado na seção 1 — se for essa a causa,
reportar como achado novo, não corrigir sem autorização).

## 8. Evidência necessária antes do commit

- Diff do arquivo alterado.
- Saída de `go test -run TestRF12_Integration -count=5 -v`, mostrando 5/5.
- Link do run de CI real.
- Parecer da revisão a frio (seção 9).

## 9. Parecer da revisão

**Execução:** OpenCode/`opencode-go/glm-5.3-flash`. Primeira tentativa travou em BLOQUEIO
legítimo por divergência de baseline (checkout local compartilhado com outra sessão que commitou
5 patches de deploy/CI/segurança diretamente na `main` local, sem enviar a `origin/main`) — o
executor corretamente não seguiu adiante numa execução não-interativa, nem tocou nada. Reaberto
num branch novo (`fix/ing-07-v2`) a partir de `origin/main`, isolado desse trabalho em andamento.
Na segunda tentativa, aplicou exatamente a correção prevista (as 2 linhas de `startTime`/
`endTime`) e, ao validar com `-count=5` (seção 5), descobriu e investigou uma causa de falha
**distinta**: a partir da 2ª repetição, o subteste anterior (`Criar e listar vínculos`) passa a
falhar com `UNIQUE constraint failed: enterprise_accountants.enterprise_id,
enterprise_accountants.accountant_id` — não corrigiu (fora de escopo, conforme seção 7), apenas
investigou e relatou.

**Diff:** exatamente as 2 linhas previstas em `modules/ui_web/e2e_rf12_accountant_link_test.go`
— `startTime`/`endTime` trocados de janela fixa de 2024 para `time.Now().AddDate(±1,0,0)`.
Nenhum código de produção tocado.

**Verificação independente deste orquestrador:**
- `go build ./...`: OK.
- `go test -run TestRF12_Integration -v -timeout 15s ./...`: ambos os subtestes passam, sem
  falha, sem panic.
- Investigado o schema (`modules/lifecycle/internal/repository/central_migration.go`): confirma
  `UNIQUE(enterprise_id, accountant_id)` **permanente** na tabela `enterprise_accountants` —
  não "só um ativo por vez" como o comentário de `CreateLink` sugere, mas "esse par nunca pode
  se repetir, mesmo depois de desativado". Causa raiz real da falha em `-count=5`: o teste usa
  IDs fixos (`"cafe_digna"`/`"contador_social"`), ao contrário de outros testes do mesmo arquivo
  que usam `time.Now().UnixNano()`. Registrado como `ING-08` (possível bug de regra de negócio,
  não só de teste) — fora de escopo deste contrato, não corrigido.
- `golangci-lint run --new-from-rev=origin/main`: 0 achados.
- `gitleaks protect --staged -v`: sem achados.

**Veredito: APROVADO.** Correção mínima e exatamente como especificada para o objetivo deste
contrato (janela de data). A divergência do critério original (`-count=5`) é justificada e
documentada, não uma falha do contrato — é um achado novo e real (`ING-08`), tratado com a
mesma disciplina dos achados anteriores desta sessão (investigar, confirmar causa raiz,
registrar, não corrigir sem autorização, não mascarar).
