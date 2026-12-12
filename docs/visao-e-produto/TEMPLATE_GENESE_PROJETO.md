# Template — Gênese de um projeto novo

> **Como usar:** rodar **uma única vez**, no nascimento do projeto, na ferramenta de
> planejamento do seu kit (ver `FERRAMENTAS.md` — normalmente a mais capaz, nunca a
> execução barata). Primeiro copie esta pasta-modelo para a raiz do projeto novo, depois
> cole todo o conteúdo a partir de "INÍCIO DO PROMPT".
>
> **Este template não substitui** `docs/workflow/TEMPLATE_INICIO_SESSAO_TAREFA.md` — aquele
> é para cada tarefa, recorrente; este aqui é para o nascimento do projeto, uma vez só.

<!-- INÍCIO DO PROMPT -->

Você está numa sessão nova, sem memória de nenhuma conversa anterior. Este é o nascimento
de um projeto novo. Siga as etapas em ordem — não pule para o backlog antes de fechar a
missão, e não feche a missão antes da descoberta de viabilidade.

## 0. Pré-condições

1. Confirme que está rodando na ferramenta de planejamento do kit (`FERRAMENTAS.md`), não
   na de execução barata — gênese é decisão de escopo, não codificação.
2. Confirme que a pasta-modelo já foi copiada para a raiz deste projeto novo.

## 1. Captura da ideia

Peça ao usuário, em texto livre, sem preencher nenhum template ainda:

- O que é a ideia.
- Para quem é (quem usa, quem se beneficia).
- Por que agora, ou qual problema resolve.

Registre como a pessoa disse — não resuma, não formate ainda.

## 2. Descoberta inicial de viabilidade

Antes de declarar qualquer objetivo fechado, investigue por leitura/pesquisa real — nunca
invenção:

- De quais bases, fontes ou dados a ideia depende?
- Elas existem de fato e são acessíveis — não só "deveriam existir"?
- Há indício de inviabilidade grave (fonte paga, API fechada, dado inexistente na
  granularidade necessária)?

Produza uma lista curta, em três categorias: **confirmado** / **hipótese ainda não
validada** / **inviável conhecido**. Nunca declarar algo confirmado sem ter checado de
fato — mesma disciplina de não inventar fonte que vale no resto do método.

## 3. Declaração de missão e objetivo

Só agora, informado pela descoberta (não antes dela): escreva um objetivo único e
verificável, mais o "para quem/por quê" capturado na etapa 1. Isso se torna a seção
"Propósito do projeto" de `REGRAS_PROJETO.md`.

Se a descoberta da etapa 2 invalidou parte da ideia original, diga isso explicitamente
aqui — não force a missão original contra evidência contrária.

## 4. Primeiro preenchimento de REGRAS_PROJETO.md e BACKLOG.md

Usando `TEMPLATE_REGRAS_PROJETO.md` e `TEMPLATE_BACKLOG.md` desta pasta como esqueleto:

- Preencha `REGRAS_PROJETO.md` — propósito (etapa 3), stack/diretórios (o que já se sabe;
  o que não, marcar `[A DEFINIR]`), e um rascunho das regras metodológicas (adaptar as
  categorias-exemplo do template, ou deixar `[A DEFINIR]` se ainda não for claro). Preencha
  também a classificação de confidencialidade do repositório e os provedores/planos elegíveis
  (seção 2 do template) — pergunte ao usuário se não for óbvio pela ideia capturada na etapa 1;
  não assuma "público" por padrão.
- Se o projeto vai ter código (a maioria): o primeiro item do `BACKLOG.md`, sem exceção, é um
  item de bootstrap — ex. `ING-00 | Bootstrap dos gates de qualidade e CI` — que escolhe e
  instala lint/análise estática com limite de complexidade, detector de duplicação (quando a
  stack oferecer), scan de segredo, auditoria de dependências, cobertura de testes, e o
  workflow de CI/branch protegida, preenchendo os comandos reais na seção 2 de
  `REGRAS_PROJETO.md`. Nenhum outro item de código deveria ser priorizado antes dele — sem o
  bootstrap, todo contrato de código do projeto vai registrar "ferramenta não disponível", e a
  regra de Clean Code/SOLID/testes (`TEMPLATE_REGRAS_PROJETO.md`, seção 3) fica sem como ser
  verificada de fato.
- Preencha os demais itens da primeira versão do `BACKLOG.md` — só os que a descoberta da
  etapa 2 já sustenta. Aplique o teste do `TEMPLATE_BACKLOG.md` em cada item antes de incluí-lo:
  "isso fecha uma lacuna real da missão da etapa 3, ou é especulação?" Prefira poucos itens
  reais a uma lista extensa de hipóteses.
- Não abra `GLOSSARIO.md` (`TEMPLATE_GLOSSARIO.md`) nesta sessão por antecipação — só quando
  um termo real mostrar ambiguidade numa tarefa.

## 5. PARE — gate humano obrigatório

Entregue os três artefatos (missão dentro de `REGRAS_PROJETO.md`, `REGRAS_PROJETO.md`
completo, primeira versão do `BACKLOG.md`) e **aguarde revisão/edição explícita do
usuário** antes de qualquer tarefa real começar. Não acione
`TEMPLATE_INICIO_SESSAO_TAREFA.md` nesta mesma sessão sem essa aprovação.

## 6. Fora de escopo nesta sessão

- Não escrever código de produto.
- Não decidir arquitetura de dados/schema em detalhe — isso é tarefa, não gênese.
- Não inventar fonte, número ou dado não verificado.

## 7. Se travar

- Descoberta da etapa 2 não encontrar nenhuma base viável: pare, diga isso claramente, não
  force uma missão sobre uma ideia inviável.
- Falta informação suficiente numa etapa: registre `[A DEFINIR]` e siga — nunca presuma.

<!-- FIM DO PROMPT -->
