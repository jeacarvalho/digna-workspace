# Ferramentas e roteamento de modelos

> Este documento define como escolher ferramentas e modelos por tarefa. O catálogo muda;
> consulte as instalações e quotas no início de cada tarefa. Não trate um nome de modelo ou
> uma ferramenta como padrão permanente.

## Princípios

1. **Papel antes do nome.** Primeiro defina se a chamada é planejamento, execução ou revisão;
   depois escolha qualquer ferramenta/modelo disponível que tenha acesso e capacidade para
   aquele papel.
2. **Custo compatível com o trabalho.** Use o modelo de menor custo/quota que consiga cumprir
   o contrato e os critérios de qualidade. Reservar modelos de maior capacidade para ambiguidade,
   arquitetura, análise de risco, falhas difíceis e revisão crítica.
3. **Acesso é requisito.** Para editar ou validar o workspace local, a ferramenta precisa ter
   acesso local autorizado. Uma ferramenta de chat/GitHub sem acesso à estação pode planejar ou
   revisar um diff fornecido, mas não substitui a execução local.
4. **Disponibilidade não é saldo.** Um modelo listado pode estar sem quota, com limite temporário,
   indisponível ou sujeito a preço variável. Confirmar o saldo/uso na ferramenta/provedor antes de
   iniciar uma tarefa paga. Se a ferramenta escolhida estiver perto do limite, usar alternativa
   com quota confirmada. Se nenhuma opção tiver custo/quota verificável, consultar o usuário; não
   afirmar que um modelo é gratuito/barato nem tentar chamadas às cegas.
5. **Contrato e aprovação continuam obrigatórios.** Um executor barato implementa o contrato
   aprovado e não redefine escopo. Uma ferramenta diferente não contorna gates humanos, regras do
   projeto, limites operacionais ou política de revisão.
6. **Não repetir descoberta de comandos.** Usar os exemplos verificados na seção “Acionamentos de
   referência”. Consultar `--help` novamente só se a instalação ou versão tiver mudado, ou se o
   comando documentado falhar.
7. **Confidencialidade decide elegibilidade antes de custo.** A classificação de confidencialidade
   do repositório (`REGRAS_PROJETO.md`, seção 2) filtra quais ferramentas/modelos/planos entram na
   comparação de custo do princípio 2 — não depois dela. Repositório sensível não considera
   endpoint gratuito nem plano que retenha/treine com os dados só porque é mais barato; na dúvida
   sobre a política de retenção de um provedor, tratá-lo como não elegível até confirmar.

## Papéis e seleção

| Papel | Trabalho | Seleção recomendada |
|---|---|---|
| **Orquestrador/planejador** | Recupera estado, esclarece ambiguidade, avalia riscos, divide o trabalho e escreve contrato executável. | Modelo com boa análise e contexto suficiente. Usar capacidade alta quando houver decisão semântica, segurança, produção, dados ou arquitetura; para documentação rotineira e escopo claro, pode usar capacidade intermediária. |
| **Executor** | Faz as alterações exatas do contrato, executa validações autorizadas e reporta evidências. | Menor custo/quota entre os modelos que conseguem editar o workspace, seguir instruções longas e usar as ferramentas exigidas. Modelos Flash/Lite/mini podem ser candidatos, mas o rótulo não prova preço nem qualidade. |
| **Revisor frio** | Em sessão nova, verifica o diff contra contrato e evidências, procurando omissões e violações. | Modelo com capacidade analítica adequada e contexto independente. Preferir ferramenta/modelo diferente do executor quando isso for viável dentro da quota; em risco alto, escolher capacidade alta. |

O orquestrador pode escolher entre Codex, OpenCode, Antigravity e outras ferramentas instaladas,
incluindo seus provedores/modelos habilitados. Não há uma sequência universal de fornecedores. A
escolha deve considerar, nesta ordem: (1) acesso necessário ao repositório e ao shell; (2) qualidade
histórica naquela classe de tarefa; (3) quota/créditos e preço efetivo atuais; (4) limite de contexto,
latência e disponibilidade. Quando duas opções atenderem igualmente, escolher a de menor custo
esperado. Em trabalho com risco elevado, qualidade e independência da revisão prevalecem sobre a
economia marginal.

### Classes de trabalho

- **Mecânico e bem especificado** — aplicar contrato/documentação simples, editar arquivos
  determinados, atualizar testes prescritos: modelo barato e executor local; sem delegar decisões.
- **Rotineiro com alguma análise** — alteração pequena com leitura de código/testes e escolha local:
  modelo de custo moderado, ainda subordinado ao contrato.
- **Planejamento ou risco alto** — semântica de dados, segurança, operação, arquitetura, fonte
  ambígua ou mudança de escopo: modelo de maior capacidade para planejar; executor pode continuar
  barato após o contrato; revisão fria de qualidade compatível com o risco.
- **Falha de validação** — após duas falhas do executor barato, parar e escalar para modelo de maior
  capacidade. Não fazer uma terceira tentativa barata. Escalar não significa relaxar testes nem
  ampliar autorização.

## Ferramentas conhecidas neste ambiente

Esta é uma lista de capacidades observadas, não um compromisso de disponibilidade. Revalidar
modelos e quotas por tarefa.

| Ferramenta | Acesso/capacidade | Uso típico |
|---|---|---|
| **Codex (conversa atual ou CLI)** | Neste ambiente, conversa com ferramentas de workspace; a CLI local `codex` oferece execução não interativa e revisão. O modelo selecionável depende da instalação/perfil atual. | Pode orquestrar; usar modelo menor como executor quando disponível e autorizado; revisar em nova sessão. `codex exec` e `codex review` estão descritos abaixo. |
| **OpenCode CLI** | Acesso local via agentes configurados e provedores habilitados; `opencode models` lista o catálogo visível ao cliente. | Executor local por contrato; também pode planejar/revisar se a capacidade e a cota forem adequadas. Não assumir que todos os modelos listados têm créditos. |
| **Antigravity CLI (`agy`)** | Acesso ao projeto local a partir do diretório corrente; lista modelos Google e outras famílias habilitadas na conta. Expõe consulta de quota. | Alternativa para planejar, implementar ou revisar conforme modelo, acesso e quota disponíveis. Confirmar modelo atual com `agy models`; nunca inferir custo apenas pelo nome. |
| **ChatGPT conectado ao GitHub** | Pode ler o repositório conectado; não deve ser presumido capaz de executar comandos contra arquivos que existem somente na estação. | Planejamento, redação e revisão de diff remoto; execução local fica com Codex CLI, OpenCode, Antigravity ou outra ferramenta com shell/workspace. |
| **Copilot/Gemini em chat sem workspace** | Sem acesso local por padrão; requer a ponte manual de `docs/contratos/TEMPLATE_PONTE_MANUAL.md`. | Revisão/execução manual quando a evidência textual bastar. Aplicar as políticas de conta/organização e não enviar material restrito sem autorização. |
| **Provedores via OpenRouter ou OpenCode** | Catálogo e preço dependem da conta, do cliente e da data. | Escolher por papel e preço efetivo; seguir `docs/custos-e-contexto/OPENROUTER.md` quando OpenRouter estiver no caminho. |
| **Modelos locais (por exemplo, via Ollama)** | Só disponíveis se o servidor local estiver ativo e o modelo aparecer no cliente. | Úteis para tarefas mecânicas sem custo de API, desde que desempenho, contexto e privacidade sejam suficientes; não presumir que estar listado prova que o servidor está rodando. |

Claude Code não é um requisito do método. Se instalado futuramente, entra no mesmo processo de
verificação de acesso, modelos e limites; não recebe papel fixo por marca.

### Observações datadas (candidatos de modelo, benchmarks, uso medido)

Esses registros mudam rápido e poluem a leitura deste documento a cada tarefa — ficam em
`docs/custos-e-contexto/OBSERVACOES_FERRAMENTAS.md`, separados dos princípios estáveis acima.
Consultar lá quando precisar de histórico de candidatos/benchmarks, e revalidar a data antes de
tratar qualquer número como atual.

## Verificação de catálogo, quota e custo

Execute apenas as consultas da ferramenta escolhida, sem iniciar uma chamada generativa só para
descobrir modelos:

```bash
# OpenCode: filtre o catálogo para candidatos; não cole a listagem completa no prompt.
# A consulta pode escrever logs locais.
opencode models | rg '^(opencode-go/(mimo|glm|qwen)|opencode/.*free|ollama/.*coder)'

# Antigravity: catálogo e quota da conta; a consulta pode iniciar serviço local e gravar logs.
agy models
agy usage --json

# Codex CLI: opções de chamada/modelo da versão instalada
codex exec --help
codex review --help
```

No Codex conversacional, verificar a seleção de modelos e o uso no próprio cliente. A CLI Codex
aceita `--model`, mas não presume catálogo universal: usar um identificador já disponível para a
conta/perfil. OpenCode pode listar modelos de vários provedores; a listagem não é confirmação de
saldo. Conferir a quota na interface do provedor/cliente aplicável. A consulta `agy usage` é
específica da conta Antigravity e não deve ser usada como proxy para outras ferramentas. O
comando histórico `oq` não estava no `PATH` desta estação em 09/12/2026; templates não devem
depender dele como medidor universal de quota.

**Nota de sandbox, verificada nesta estação:** `opencode models` pode falhar se o cliente não
puder escrever no log em `~/.local/share/opencode/`; `agy models` pode iniciar serviço local,
gravar log em `~/.gemini/antigravity-cli/` e abrir listener localhost. Essas consultas não são
geração de resposta, mas não são livres de efeitos locais. Se o sandbox bloquear, não tente
contornar com flags perigosas: use o cliente fora do sandbox apenas quando autorizado ou escolha
uma fonte de catálogo/quota que esteja acessível.

Quando houver preço em moeda, conferir o preço atual e estimar entrada, saída e retries. Quando a
conta usar quota compartilhada, conferir os limites de tempo/semana e registrar a família de quota
consumida. Não transformar saldo percentual de hoje em documentação permanente. Se preço/quota não
forem expostos, registrar “não informado” e escolher de acordo com uma opção explicitamente coberta
pela assinatura, sem prometer que será a mais barata.

## Acionamentos de referência

Os exemplos abaixo foram conferidos contra as ajudas locais e exercitados em chamadas isoladas
em 09/12/2026. São modelos de comando, não autorização para executar uma tarefa. Troque caminhos,
modelo, agente e prompt pelos dados do contrato; nomes de agentes são específicos de cada projeto.
Não passe segredos nem use flags que contornem sandbox/aprovações. As chamadas do benchmark
confirmaram OpenCode run com modelo, Antigravity com --model/--mode/--print e Codex exec com o
modelo selecionado. Nem toda combinação de flags/agentes foi exercitada; consulte --help se a
versão mudar ou o comando falhar.

### OpenCode

```bash
cd /caminho/da/raiz-do-projeto
opencode run \
  --agent executor-mecanico \
  --model opencode-go/mimo-v2.6-flash \
  --file docs/contratos/ID_DA_TAREFA.md \
  "Execute exatamente o contrato anexado. Pare se a baseline ou o escopo divergirem."
```

Para revisão fria, iniciar chamada nova e anexar contrato, diff e evidências — não reutilizar a
sessão do executor:

```bash
opencode run \
  --agent revisor \
  --model <provedor/modelo-disponivel> \
  --file docs/contratos/ID_DA_TAREFA.md \
  --file /tmp/diff-da-tarefa.diff \
  "Faça revisão fria independente. Não altere arquivos nem execute comandos. Verifique critérios e limites do contrato."
```

`--agent` usa o agente configurado no projeto; `--model` substitui o modelo para aquela chamada.
Os agentes locais ficam em `.opencode/agents/` e a configuração do projeto em `opencode.jsonc`;
confirme o nome ali antes de usar. No `observatorio-niteroi`, os nomes confirmados são
`planejador`, `executor`, `executor-mecanico` e `revisor`. Se outro projeto não tiver agente
configurado, não adivinhe um nome: use a configuração padrão documentada pela instalação ou
escolha outro cliente.

### Antigravity

```bash
cd /caminho/da/raiz-do-projeto
agy models
agy usage --json
agy --model <modelo-disponivel> --mode accept-edits --print \
  "Leia docs/contratos/ID_DA_TAREFA.md e execute exatamente esse contrato neste workspace. Pare diante de qualquer divergência."
```

Para uma execução que não deva editar, usar `--mode plan` ou a opção de somente leitura disponível
na versão instalada. Confirmar as opções com `agy --help` somente se esta ajuda deixar de refletir
a instalação. Nunca usar `--dangerously-skip-permissions` por conveniência.

### Codex CLI

```bash
cd /caminho/da/raiz-do-projeto
codex --ask-for-approval on-request exec \
  --model <modelo-visivel-no-catalogo-local> \
  --cd /caminho/da/raiz-do-projeto \
  --sandbox workspace-write \
  "Leia docs/contratos/ID_DA_TAREFA.md e execute exatamente o contrato. Pare se a baseline divergir."
```

Revisão a frio de diff ainda não commitado:

```bash
codex review --uncommitted \
  "Leia docs/contratos/ID_DA_TAREFA.md. Revise o diff em sessão nova; não altere arquivos nem execute operações externas."
```

Revisão a frio de commit:

```bash
codex review --commit <SHA> \
  "Leia também docs/contratos/ID_DA_TAREFA.md. Revise este commit em sessão nova; não altere arquivos nem execute operações externas."
```

No Codex CLI 0.155.1 desta estação, --ask-for-approval é opção global: coloque-a antes de
exec (codex --ask-for-approval on-request exec ...). A forma codex exec --ask-for-approval ...
foi rejeitada localmente como argumento inesperado. codex --help, codex exec --help e
codex review --help foram conferidos em 09/12/2026; releia a ajuda se a versão mudar ou o
comando falhar. Para revisão com modelo selecionado, coloque a opção global antes do subcomando,
por exemplo codex --model <modelo> review --uncommitted .... A CLI ainda pode exigir login/perfil.
Não usar --dangerously-bypass-approvals-and-sandbox.

### Execução manual de comando

Copiar o exemplo já revisado pelo orquestrador para o canal de execução disponível. Se houver
shell, montar um comando estruturado por argumento e salvar prompt longo em arquivo; não interpolar
texto variável com `$(...)`, `eval` ou JSON como se fosse escaping de shell. Revisar caminhos e
flags antes de executar.

## Ciclo planejador → executor → revisor

1. O orquestrador escolhe modelo/ferramenta para planejar com custo proporcional à ambiguidade e ao
   risco, recuperando apenas o contexto necessário.
2. Produz um contrato completo com baseline, arquivos autorizados, validação, gates e comandos
   exatos de acionamento já escolhidos. Em tarefas simples, manter o contrato sucinto sem pular
   campos obrigatórios.
3. Para após o contrato e aguarda aprovação explícita quando o processo exigir.
4. O executor barato recebe contrato, arquivos exatos e um comando pronto desta referência; não
   precisa pesquisar CLIs, agentes ou nomes de modelo.
5. O orquestrador verifica diff, validações e resultados; após duas falhas do executor barato,
   escala uma vez para modelo de maior capacidade.
6. O revisor recebe pacote frio e executa somente validações seguras e repetíveis; não repete
   operação externa ou irreversível.
7. Registra no contrato/status: ferramenta, modelo/provedor, papel, quota/preço (ou “não
   informado”), chamadas/retries e resultado. Para OpenRouter, registrar também as métricas da
   chamada conforme `docs/custos-e-contexto/OPENROUTER.md`.

**Revisão a frio.** O revisor atua em sessão nova, sem histórico da execução. Recebe contrato,
diff e evidências, não um resumo persuasivo do executor. Se não tiver shell, o orquestrador faz as
verificações seguras e registra quem as executou.

**Um contrato, um item.** Não empacotar itens diferentes do backlog num único contrato para
economizar uma chamada. Uma terceira tentativa barata também é proibida: após duas falhas,
escalar ou replanejar com o modelo capaz. Para uma mudança arquitetural que legitimamente
atravessa vários itens coordenados, usar o padrão de épico técnico de
`docs/visao-e-produto/TEMPLATE_BACKLOG.md` — continua sendo um contrato por item, só com um
documento-guia compartilhado para a sequência.

## Contexto e custo

OpenRouter é provedor, não papel. Antes de escolher seu modelo/roteamento, aplicar
`docs/custos-e-contexto/OPENROUTER.md`: contexto mínimo, prefixo estável, cache sem falsa memória,
limites de geração e medição de tokens/custo/retries. Não transportar preço, TTL ou parâmetro de
um provedor para outro.
