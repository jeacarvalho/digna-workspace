# Template — Contrato Executável de Tarefa

> Preencher todos os oito campos antes de acionar o executor (ferramenta/modelo barato, ou
> a ponte manual). O contrato resolve escopo, arquitetura, formato e validação; o executor
> não decide esses pontos. Se um campo obrigatório estiver indefinido, a tarefa está
> bloqueada — pare e pergunte, não improvise. A seção 9 (parecer da revisão) é a única que o
> planejador deixa em branco ao entregar o contrato — o revisor a preenche depois da execução.
>
> **Proporcionalidade sem atalho:** tarefa pequena pode preencher os oito campos de forma
> sucinta, mas não pode pular nenhum. Tarefa que toca dados pessoais, autenticação,
> pagamento, segredo/chave ou infraestrutura de produção exige o mesmo contrato completo
> mesmo quando parecer trivial — é exatamente aí que um atalho sai mais caro.
>
> **Qualidade de código, sempre que a tarefa cria ou altera código:** o contrato orienta o
> executor a aplicar Clean Code (nomes que revelam intenção, funções pequenas e coesas,
> responsabilidade única, baixo acoplamento, sem duplicação relevante) e os princípios SOLID
> aplicáveis à stack — **sem abstração especulativa**: SOLID reduz acoplamento que já existe no
> código tocado, não antecipa extensão hipotética; a Navalha de Occam da seção 1 prevalece sobre
> aplicar os cinco princípios por obrigação — e a acompanhar o código novo/alterado de testes
> unitários proporcionais ao risco, sem regressão de cobertura frente à baseline da seção 2.
> Isso é regra padrão do método (ver `REGRAS_PROJETO.md`, seção 3) e é citado por nome/número na
> seção 3 deste contrato — não fica implícito. Essas exigências não dependem só da leitura do
> executor/revisor: a seção 5 deste contrato inclui os comandos objetivos
> (lint/complexidade/duplicação) que a stack oferecer — "seguir Clean Code" não é promessa em
> prosa, é comando que roda e pode falhar.
>
> **Integridade dos gates e dependência nomeada:** config de lint/cobertura/complexidade/scan de
> segredo e teste já existente são somente leitura por padrão (seção 2) — enfraquecer teste,
> pular (`skip`/`xfail`) ou suprimir alerta sem autorização nominal no contrato invalida a
> validação, mesmo que ela termine "verde". Dependência nova só existe se nomeada na seção 2
> pelo planejador, com versão e registro/fonte verificados; um nome que o executor "lembrou" não
> conta — é **BLOQUEIO**. Regra padrão do método (ver `REGRAS_PROJETO.md`, seção 3).
>
> **Segurança de segredo e dependências, em todo contrato que crie ou altere código:** o scan de
> segredo/credencial roda sobre o diff, imediatamente antes do commit — achado é sempre
> **BLOQUEIO** (seção 7), sem aceitação de risco possível. Quando a stack oferecer, a auditoria
> de vulnerabilidade de dependências separa achado **introduzido por esta tarefa** (**BLOQUEIO**)
> de achado **pré-existente fora do escopo** (decisão do planejador/humano, registrada em
> `REGRAS_PROJETO.md`, seção 3 — o executor nunca decide isso por conta própria). Regra padrão
> do método (ver `REGRAS_PROJETO.md`, seção 3).

## 1. Objetivo e não-objetivos

**Identificador da tarefa:** `<ID do item de backlog>`

**Status do contrato:** `rascunho / aprovado / em execução / executado / revisado / merged /
abandonado` — atualizar conforme a tarefa avança; um contrato em `docs/contratos/` sem status
atualizado não serve de referência de formato para a próxima tarefa (ver
`TEMPLATE_BACKLOG.md`, "Manter Estado atualizado").

**Executor escolhido:** `<ferramenta + provedor/modelo exatos, ou “manual”>` — escolhido nesta tarefa por acesso ao workspace, capacidade suficiente e menor custo/quota elegível; verificação feita em `<data>` usando `<catálogo/interface/comando>`.

**Quota/custo:** `<quota disponível ou coberta pela assinatura, preço/limite conhecido, ou “não informado”; nunca inferir saldo pela lista de modelos>`.

**Comando de acionamento do executor:** `<comando pronto, completo e revisado conforme FERRAMENTAS.md; não deixar para o executor descobrir flags/agente/modelo>`.

**Revisor frio escolhido:** `<ferramenta + provedor/modelo>` — sessão independente com capacidade proporcional ao risco. Se não tiver acesso ao shell, indicar quem executará cada verificação repetível.

**Contexto mínimo necessário:** `<arquivos e seções que o executor deve ler; não anexar acervo completo por padrão>`

**Roteamento OpenRouter, quando aplicável:** `<modelo/provedor, prefixo reutilizável, session_id/sticky routing, limite de saída/raciocínio e métricas previstas; seguir docs/custos-e-contexto/OPENROUTER.md. Cache não substitui contexto mínimo nem reduz a janela.>`

**Objetivo único e verificável:**

- <Resultado concreto, delimitado a um domínio ou fluxo ponta a ponta.>

**Não-objetivos:**

- <Alterações, fontes, domínios e expansões explicitamente proibidos.>
- Não alterar regras do projeto (`REGRAS_PROJETO.md`) nem o formato deste template.
- Não tratar mais de um item de backlog neste contrato — um item diferente é um contrato novo.
  Para mudança arquitetural que atravessa vários itens coordenados, ver o padrão de épico
  técnico em `docs/visao-e-produto/TEMPLATE_BACKLOG.md` — continua um contrato por item.

**Verificação antes de fechar o contrato (responder as duas, por escrito, aqui):**

- *Pré-mortem:* se esta entrega falhar depois de aceita, qual é a causa mais provável? O
  contrato já cobre a validação ou evidência que pegaria isso antes do commit?
- *Navalha de Occam:* existe forma de entregar o mesmo objetivo com menos arquivos, menos
  passos ou menos acoplamento do que este contrato está pedindo? Se sim, simplifique antes
  de entregar ao executor — não documente a versão complexa "para registro".

## 2. Arquivos prováveis de alteração

**Arquivos que o executor pode criar ou alterar:**

- `<caminho/exato>` — <finalidade e formato já decidido.>

**Arquivos e diretórios somente de leitura:**

- `<caminho/exato>` — <evidência a consultar.>

**Configuração de qualidade/segurança e testes existentes — somente leitura, salvo autorização
nominal:** arquivo de lint, limiar de cobertura/complexidade, detector de duplicação, scan de
segredo e teste já existente não entram na lista acima por padrão, mesmo que a tarefa toque o
mesmo módulo. Alterar algum exige nomear o caminho exato aqui com o motivo; sem isso, alterá-lo
é **BLOQUEIO** (`REGRAS_PROJETO.md`, seção 3).

- `<caminho/exato, ou "nenhum">` — <motivo da autorização, quando houver.>

**Dependências novas autorizadas nesta tarefa:**

- `<nome exato do pacote>` `<versão>` `<registro/fonte verificados pelo planejador, ou
  "nenhuma dependência nova nesta tarefa">` — dependência não listada aqui é **BLOQUEIO**
  (`REGRAS_PROJETO.md`, seção 3).

**Baseline de cobertura (quando a tarefa cria ou altera código):**

- Cobertura atual do código a ser alterado, medida por `<comando>`: `<X% ou "não medido ainda">`.
- Limiar mínimo do projeto, se houver (`REGRAS_PROJETO.md`, seção 2): `<X% ou "nenhum
  definido">`. Sem limiar explícito, a seção 5 compara contra a cobertura atual registrada
  aqui — não pode regredir.

**Baseline de execução do workspace:**

- Alterações pré-existentes do usuário a preservar: `<caminhos e hashes, quando relevante>`.
- Artefatos já criados ou alterados pelo planejador: `<contrato, índices e demais arquivos>`.
- Arquivos que o executor poderá criar ou alterar: `<caminhos exatos>`.
- Estado staged permitido: `<normalmente nenhum>`.

O contrato deve descrever o estado esperado no início da execução, incluindo os artefatos
produzidos pelo próprio planejador. Qualquer divergência bloqueia a execução; o executor não
deve corrigir a baseline por conta própria.

Qualquer necessidade de alterar outro caminho bloqueia a execução e exige revisão do
contrato por quem planejou.

## 3. Regras do projeto que precisam ser preservadas

Citar pelo nome/número cada regra de `REGRAS_PROJETO.md` que se aplica a esta tarefa,
registrando como ela é atendida — inclusive quando não houver dado do tipo que a regra
cobre.

## 4. Semântica dos dados e limites metodológicos

- **Fonte, publicador e URL:** <somente valores confirmados — não inventar.>
- **Competência/data de referência:** <período do dado; não confundir com data de coleta.>
- **Universo e unidade de observação:** <o que cada registro representa.>
- **Campos, cálculos e unidades:** <definições confirmadas; termo ambíguo do domínio vai para
  `docs/visao-e-produto/GLOSSARIO.md` (`TEMPLATE_GLOSSARIO.md`), não só para esta seção.>
- **Proxies e ausências:** <rótulos e tratamento de desconhecido; ausência não vira zero.>
- **Lacunas:** <o que a entrega não comprova nem resolve.>

## 5. Comandos exatos de validação

Comandos completos, determinísticos, sem placeholders — os comandos reais do stack deste
projeto, definidos em `REGRAS_PROJETO.md` (testes, lint, build). Separar:

1. pré-validações somente leitura;
2. construção e testes do artefato;
3. operações com efeito externo, como deploy, publicação ou rollback;
4. validações posteriores;
5. verificações que o revisor pode repetir com segurança.

Para cada build, teste ou import, considerar arquivos gerados, caches, bytecode, logs, bancos
temporários e outros efeitos colaterais. Saídas devem ficar fora do artefato ou ser
explicitamente previstas no manifesto. Comparações de estado devem usar campos operacionais
relevantes, sem depender de metadados voláteis que produzam falsas divergências.

Quando a tarefa cria ou altera código, o passo 2 (construção e testes) inclui o comando de
testes unitários do código novo/alterado — casos de borda relevantes incluídos, e para bugfix,
o teste que reproduz o defeito antes da correção — com relatório de cobertura quando a stack
oferecer um. Comparar contra o limiar definido em `REGRAS_PROJETO.md`, seção 2, usando a
baseline de cobertura registrada na seção 2 deste contrato; na ausência de limiar explícito, a
cobertura das linhas/branches alteradas não pode regredir frente a essa baseline.

O passo 2 também inclui lint/análise estática (regras de tamanho de função e complexidade
ciclomática) e, quando a stack oferecer, detector de duplicação — comandos definidos em
`REGRAS_PROJETO.md`, seção 2. Nenhum teste existente pode ser removido, pulado (`skip`/`xfail`)
ou enfraquecido, e nenhuma supressão de alerta nova (`eslint-disable`, `# noqa`, `// nolint`,
`# nosec`, `# gitleaks:allow` ou equivalente) pode ser introduzida, a menos que a seção 2 deste
contrato autorize nominalmente — validação "verde" não vale se passou porque a régua foi
afrouxada (ver seção 6 e seção 8).

O passo 2 termina, imediatamente antes do commit, com o scan de segredo/credencial sobre o diff
staged — não só o estado anterior à tarefa, que o passo 1 já cobriu. Achado de segredo é sempre
**BLOQUEIO** (`REGRAS_PROJETO.md`, seção 3): remover/rotacionar antes de comitar, nunca aceitar
o risco. Quando a stack oferecer, a auditoria de vulnerabilidade de dependências também roda
aqui, sobre o lockfile resultante: achado de severidade alta/crítica **introduzido ou agravado
por esta tarefa** é **BLOQUEIO**; achado **pré-existente e fora do escopo desta tarefa** só
bloqueia se a seção 2 ainda não tiver registrado a decisão do planejador/humano sobre ele
(`REGRAS_PROJETO.md`, seção 3) — o executor nunca decide isso por conta própria. Qualquer
dependência nova precisa estar nomeada na seção 2 deste contrato; dependência não nomeada ali é
**BLOQUEIO** (não instalar, perguntar).

Antes de classificar um comando como seguro ou repetível, inspecionar o código que ele chama:
caminhos absolutos, fixtures, modo de abertura de recursos, rede, processos e cleanup. Um teste
pode tocar a base operacional mesmo quando seu nome sugere apenas leitura ou quando isso já faz
parte da rotina do projeto. Se o efeito não puder ser isolado, ele deve ser declarado e medido no
contrato, não descoberto pelo executor.

Em SQLite, distinguir explicitamente `.db`, `-wal` e `-shm`. Conexões `mode=ro` podem criar
sidecars; abertura leitura-escrita e fechamento limpo podem provocar checkpoint e remover sidecars.
Não usar presença, ausência ou hash desses arquivos como sinônimo automático de alteração de dados.
Quando aplicável, definir o aceite por hash do `.db`, conteúdo esperado do WAL e fingerprint lógico,
registrando as transições de sidecars. Nunca recriar, apagar ou reparar sidecars manualmente para
satisfazer uma validação.

## 6. Critérios objetivos de aceitação

- [ ] <Resultado observável e mensurável, com valores esperados quando disponíveis.>
- [ ] Todos os comandos da seção 5 terminaram com sucesso.
- [ ] Somente os arquivos autorizados na seção 2 foram alterados.
- [ ] As lacunas e limitações da seção 4 permanecem explícitas.
- [ ] (Se a tarefa criou/alterou código) o código segue Clean Code e os princípios SOLID
      aplicáveis à stack, passa pelo lint/análise estática e pelo detector de duplicação
      definidos em `REGRAS_PROJETO.md`, e o comportamento novo/alterado está coberto por
      testes unitários proporcionais ao risco, sem regressão de cobertura.
- [ ] Scan de segredo/credencial sem achado (achado de segredo é sempre BLOQUEIO, nunca aceito).
      Auditoria de dependências (quando aplicável): nenhum achado de severidade alta/crítica
      introduzido por esta tarefa; achado pré-existente fora do escopo está coberto por decisão
      já registrada em `REGRAS_PROJETO.md`, seção 3.
- [ ] Nenhum teste existente foi removido, pulado ou enfraquecido, e nenhuma supressão de alerta
      nova foi introduzida fora das autorizadas na seção 2.
- [ ] Nenhuma dependência foi adicionada além das nomeadas na seção 2.

## 7. Comportamento esperado em caso de falha

- Parar e responder **BLOQUEIO** diante de lacuna de contrato, conflito de regras, fonte
  não confirmada ou necessidade de ampliar escopo.
- Toda operação de escrita externa deve ter pré-condições verificadas por comandos, não apenas
  descritas em prosa. Em rollback ou recuperação, identificar o estado inicial, o alvo exato,
  os estados permitidos e qualquer mudança externa que invalide a autorização. Na dúvida,
  falhar sem escrever.
- O diagnóstico também está limitado pelo contrato e é somente leitura por padrão. Não abrir uma
  origem real em modo leitura-escrita nem executar um experimento com efeito lateral apenas para
  confirmar uma hipótese. Reproduzir a hipótese em fixture/cópia isolada ou responder **BLOQUEIO**
  para retificação. Se ocorrer um efeito não previsto, preservar e relatar integralmente a evidência,
  mesmo quando o arquivo principal ou os dados permanecerem inalterados.
- Registrar comando, resultado e erro essencial de cada validação malsucedida.
- **Diante de comportamento inesperado** (não é só "a validação deu vermelho", é "o resultado
  não bate com o que eu esperava" — vale tanto para bug de código quanto para dado/número
  estranho), aplicar antes de qualquer remendo:
  1. Isolar o sintoma observado da causa provável — não são a mesma coisa.
  2. Formular pelo menos duas hipóteses concorrentes para a causa.
  3. Coletar evidência factual para cada hipótese (ler código, dado, log ou configuração
     relevante) **antes** de editar qualquer coisa — nunca remendar no chute.
  4. Checar se a correção ainda cabe nos arquivos autorizados da seção 2; se não couber,
     isso é **BLOQUEIO**, não uma ampliação silenciosa de escopo.
  5. Corrigir só então, cobrindo a causa com uma validação que a capturaria de novo.
  Se, depois da evidência, ainda houver mais de uma hipótese plausível sem nada que desempate:
  isso também é **BLOQUEIO** — parar e perguntar, não escolher a que parece mais provável.
- Após **duas falhas de validação** com a ferramenta/modelo barato, escalar para a
  ferramenta/modelo caro — não tentar uma terceira vez com o barato. **REPROVADO** no parecer
  do revisor (seção 9) conta como falha de validação para esta regra — não é uma categoria
  separada que escapa da contagem.

## 8. Evidência necessária antes do commit

- Diff completo dos arquivos autorizados.
- Comandos executados e resultados essenciais.
- Lista de testes removidos/alterados e de supressões de alerta adicionadas nesta tarefa — "nenhuma" é
  uma afirmação válida, não uma omissão; o revisor confere essa lista contra o diff completo.
- Declaração explícita das lacunas não resolvidas.
- Parecer de quem revisou, e correções posteriores, se houver.
- A revisão independente deve reexecutar todas as validações seguras e aplicáveis, usando
  diretório e arquivos de evidência separados. Operações irreversíveis ou com efeito externo
  não devem ser repetidas. Se o revisor não tiver shell, o orquestrador fará as reexecuções e
  registrará explicitamente quem as realizou.
- Este contrato, mais os pontos acima, formam o dossiê completo que vai para a revisão a
  frio (`FERRAMENTAS.md`) — o pacote deve se sustentar sozinho, sem exigir que o revisor
  pergunte "o que você quis dizer" sobre a execução.
- Para chamadas via OpenRouter, quando os dados estiverem disponíveis: modelo/provedor, tokens de
  entrada/saída, `cached_tokens`, `cache_write_tokens`, reasoning, retries/chamadas auxiliares e
  custo total. Campo ausente deve ser marcado “não informado”, nunca presumido como zero.

## 9. Parecer da revisão (preenchido pelo revisor frio, depois da execução)

**Veredito:** `APROVADO / APROVADO COM RESSALVAS / REPROVADO`.

**Achados**, se houver, um por linha: `<severidade: alta/média/baixa> | <arquivo:linha> |
<descrição>`. Vazio é uma afirmação válida ("nenhum achado"), não uma omissão.

**Os critérios de aceite da seção 6 de fato provam o objetivo da seção 1, ou só foram
marcados?** `<concordo / não concordo, e por quê>` — critério fraco descoberto na revisão é
achado desta seção, não aprovação automática por ter sido cumprido.

**Regras de desfecho:**

- `REPROVADO` conta como falha de validação para a regra de escalada da seção 7 — duas rodadas
  reprovadas pelo executor barato escalam para o modelo caro, não uma terceira tentativa.
- `APROVADO COM RESSALVAS`: cada ressalva não corrigida antes do merge vira item de backlog com
  ID próprio, registrado aqui — "ressalva" não é forma de aprovar sem registrar o que falta.
- Merge só ocorre com veredito `APROVADO` ou `APROVADO COM RESSALVAS` já registrado aqui (ver
  `TEMPLATE_INICIO_SESSAO_TAREFA.md`); `REPROVADO` volta para o executor ou escala, nunca vai a
  merge.

**Telemetria mínima do método (obrigatória, independente de FinOps):**

- Falhas de validação nesta tarefa: `<0 / 1 / 2+>`.
- Escalou para ferramenta/modelo caro: `<sim / não>`.
- Revisor achou defeito real: `<sim / não>`; se sim, severidade: `<alta / média / baixa>`.
