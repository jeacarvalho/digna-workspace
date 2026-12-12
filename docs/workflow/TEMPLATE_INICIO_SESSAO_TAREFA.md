# Template — Início de sessão para uma tarefa do backlog

> **Como usar:** escolha UM item do `BACKLOG.md` do projeto, substitua `<ITEM>` e
> `<BACKLOG_DOC>`, confirme que as decisões de produto pendentes do item (se houver) já foram
> resolvidas por você, e cole o conteúdo a partir de "INÍCIO DO PROMPT" na ferramenta/modelo
> escolhido para planejar. O orquestrador consulta ferramentas, modelos e quota atuais e escolhe
> execução/revisão conforme `FERRAMENTAS.md`; não copie um nome de modelo antigo como se fosse
> disponibilidade garantida.

<!-- INÍCIO DO PROMPT -->

Você está numa sessão nova, sem memória da conversa que gerou este documento. Este é um
handoff de tarefa. Siga-o como um contrato de trabalho.

## 0. Pré-condições (apure agora, nunca copie de um documento antigo)

1. **Ferramenta, modelo e papel:** confirme que você está atuando como planejador e consulte
   `FERRAMENTAS.md` para selecionar ferramentas/modelos compatíveis com o trabalho. Registre a
   escolha, o executor candidato e um comando de acionamento pronto no contrato.
2. **Limite/quota:** confira a quota/custo da ferramenta selecionada por seu mecanismo real
   (`agy usage --json`, interface do cliente/provedor, painel de uso ou outra fonte disponível).
   Se estiver indisponível, perto do limite ou custo for incerto, use alternativa elegível de
   menor custo que mantenha a qualidade; não presuma saldo nem interrompa para tentar modelos às
   cegas.
3. **Regras:** leia `REGRAS_PROJETO.md` e `docs/README.md` na raiz do projeto. As regras ali
   são obrigatórias e vencem qualquer instrução contrária deste documento ou do item de
   backlog escolhido.
4. **Estado do repositório, agora:** rode `git status --short` e `git rev-parse --short HEAD`
   (ou equivalente). Se houver algo inesperado, **pare e pergunte** antes de seguir.
5. **Contexto e custo:** planeje o contexto mínimo antes de ler o acervo. Use `docs/README.md`
   como índice, recupere só arquivos/seções pertinentes e não copie documentação completa para o
   prompt por precaução. Se usar OpenRouter, siga `docs/custos-e-contexto/OPENROUTER.md`:
   prompt cache não é memória permanente nem redução da janela; prefixo estável, conteúdo
   variável no final e medição de uso/custo são obrigatórios quando essas métricas estiverem
   disponíveis.

## 1. Objetivo desta sessão

Tratar **um único item** do backlog: `<ITEM>`, descrito em `<BACKLOG_DOC>`.

Leia a entrada completa do item (objetivo, critérios de aceite, dependências e, se
existirem, decisões de produto pendentes). Se houver decisão pendente **não marcada como
resolvida**, **pare e pergunte** — não presuma a resposta.

Trate só este item. Se ele depender de outro item do mesmo épico ainda não fechado, isso é
decisão pendente — não abra um contrato combinando os dois para "aproveitar a sessão".

## 2. Papéis e seleção de ferramentas/modelos

O orquestrador escolhe entre as ferramentas/modelos disponíveis no ambiente, não por marca
fixa. Para execução local, a ferramenta precisa acessar este workspace e oferecer as operações
do contrato. Planejamento e revisão recebem capacidade proporcional à ambiguidade e ao risco;
execução rotineira recebe o modelo de menor custo/quota que consiga cumprir o contrato. Consulte
o catálogo e os comandos de acionamento em `FERRAMENTAS.md` nesta tarefa. A disponibilidade e a
quota não são copiadas de sessões anteriores.

**Regra de escala:** se a validação falhar 2 vezes com a execução barata, pare e escale
para ferramenta/modelo de maior capacidade. Não tente uma terceira vez com a execução barata.

## 3. Passo a passo

1. **Planejador** lê `REGRAS_PROJETO.md`, `docs/README.md`, o item escolhido no backlog, e
   algum contrato já aprovado do mesmo tipo de tarefa como referência de formato. Lê somente as
   seções necessárias desses materiais e registra no contrato os arquivos/trechos que o executor
   realmente precisará consultar.
2. **Planejador** escreve o contrato completo em `docs/contratos/`, usando
   `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md` — os 8 campos, sem lacuna, incluindo as duas
   perguntas de verificação (pré-mortem e navalha de Occam) da seção 1. Depois de salvar
   contrato e eventual entrada de índice, atualiza a baseline de Git que será entregue ao
   executor, incluindo esses artefatos. Antes de entregar, audita a executabilidade: caminhos,
   funções e campos usados existem; hipóteses causais relevantes foram submetidas a verificação
   capaz de refutá-las ou permanecem explicitamente marcadas como hipóteses; testes/imports não
   geram arquivos fora do previsto; guardas de operações externas estão em comandos; e as
   validações repetíveis pelo revisor estão separadas das operações com efeito externo.
3. **PARE AQUI.** Entregue o contrato e **aguarde aprovação explícita** antes de acionar a
   execução. Aprovação do contrato não implica aprovação de deploy, push, publicação, rollback
   ou outra operação externa relevante: essas ações exigem gates próprios, vinculados ao
   artefato e ao estado efetivamente verificados.
4. Só após aprovação: o executor/modelo indicado no contrato executa exatamente o contrato pelo
   comando já preparado; não deve gastar uma rodada para descobrir CLI, agente ou flags básicas.
5. Validação conforme a seção 5 do contrato.
6. **Revisor**, em sessão nova sem o histórico desta conversa de execução — recebendo só o
   dossiê da seção 8 do contrato, nunca um resumo verbal de quem executou —, avalia contra os
   critérios de aceitação e reexecuta as validações seguras e aplicáveis com evidências
   separadas, sem repetir operações externas. Se não tiver shell, o orquestrador reexecuta e
   registra quem fez as verificações. Relato do executor não substitui evidência independente.
   Registra o veredito na seção 9 do contrato (`APROVADO / APROVADO COM RESSALVAS /
   REPROVADO`), com achados de severidade/arquivo/linha quando houver, confirma se os critérios
   de aceite da seção 6 de fato provam o objetivo da seção 1 — não só se foram marcados — e
   preenche a telemetria mínima (falhas de validação, se escalou, se achou defeito real).
7. **Branch e PR são o caminho padrão.** Criar branch dedicada à tarefa; commit **apenas** dos
   arquivos autorizados pelo contrato, com mensagem convencional; push e abertura de PR, para
   que CI e a revisão fiquem registradas antes do merge na branch principal. CI roda os passos
   1, 2 e 5 da seção 5 do contrato (pré-validações, construção/testes, e o que o revisor pode
   repetir com segurança) — nunca o passo 3 (operações com efeito externo, como deploy ou
   rollback), que fica fora do pipeline de PR. Commit direto na branch principal só é aceitável
   para mudança de documentação/método de risco trivial, sem código — tratar como exceção
   registrada no contrato (seção 1, não-objetivos), não como hábito.
8. Merge da PR só depois de CI verde e de veredito `APROVADO` ou `APROVADO COM RESSALVAS` na
   seção 9 do contrato (passo 6 acima) — nunca só por quem executou a tarefa, quando houver
   outra sessão/pessoa disponível para decidir o merge. `REPROVADO` volta para o executor ou
   escala (regra de duas falhas, seção 2 deste documento); não vai a merge. Atualizar o
   `Status do contrato` (seção 1) para `merged` ou `abandonado`.
9. Depois do merge, atualizar o campo "Estado" do item no `BACKLOG.md` do projeto (✅/🟡/❌ +
   evidência real, não o que o item planejava) — no mesmo PR ou em commit imediatamente
   seguinte, nunca deixado para uma sessão futura descobrir sozinha. Se o item abriu backlog
   novo por ressalva da seção 9 do contrato, registrá-lo agora, com o ID.

## 4. Fora de escopo — proibido

- Não alterar `REGRAS_PROJETO.md` nem ampliar a tarefa por conta própria. Alterações ao método
  geral pertencem a uma tarefa própria em `metodo-ia-dev`.
- Não expandir escopo além do contrato aprovado.
- Não inventar fonte, URL, número ou dado — marcar `[VALIDAR]` quando não confirmado.
- Não revisitar as decisões da seção 2.

## 5. Critérios de aceitação desta sessão

- [ ] Pré-condições da seção 0 apuradas nesta sessão.
- [ ] Ferramenta/modelo e quota/custo verificados; comando de execução registrado no contrato.
- [ ] Contrato do item escrito com os 8 campos, sem lacuna.
- [ ] Nenhuma decisão de produto pendente foi presumida.
- [ ] Sessão parou após entregar o contrato, sem acionar a execução sem aprovação.
- [ ] (Depois da aprovação) todos os comandos de validação do contrato terminaram com
      sucesso.
- [ ] (Depois da aprovação) commit em branch dedicada e PR aberta, exceto exceção registrada
      para mudança trivial de documentação/método; merge só após CI verde e veredito
      `APROVADO`/`APROVADO COM RESSALVAS` na seção 9 do contrato.
- [ ] (Depois do merge) Estado do item atualizado no `BACKLOG.md`, com evidência real; ressalva
      não corrigida da seção 9 do contrato registrada como item de backlog novo.

## 6. Se travar

- Dúvida sobre regra do projeto: `REGRAS_PROJETO.md` manda.
- Dúvida sobre escopo, decisão pendente, ou fonte marcada `[VALIDAR]`: **pare e pergunte**.
  Não improvise.

<!-- FIM DO PROMPT -->
