# Template — Backlog do projeto

> Preencher com itens reais e mover/renomear conforme a convenção do projeto (pode ser um
> arquivo só, ou um por área — ex. `BACKLOG_PIPELINE.md`, `BACKLOG_FONTES.md`, como
> aconteceu em `observatorio-niteroi`, onde separar os dois evitou confundir maturidade de
> processo com conteúdo faltante).

## Antes de adicionar ou priorizar um item — teste obrigatório

Pergunte: **"isso fecha uma lacuna real do objetivo declarado do projeto, ou só adiciona
detalhe a algo que já está coberto?"**

Esse teste nasceu de um erro real: um catálogo rico de fontes/possibilidades (812 camadas
de um sistema de dados geográficos, no caso de origem) gera a tentação de propor itens só
porque "a fonte existe e é catalogada" — sem checar se fecha algo que falta ou só decora
algo que já está pronto. Só o primeiro caso justifica prioridade alta.

## Formato de item

```
### Épico <PREFIXO> | Nome do épico

#### <PREFIXO>-NN | Título do item

Marco: <ex. V1 / Pós-v1> | Situação: <novo / pendência a validar / em andamento / concluído>

Objetivo: <resultado concreto e verificável>

Tarefas: <lista do que precisa ser feito>

Critério de aceite: <o que prova que terminou, de forma observável>

Estado (<data>): <✅/🟡/❌ + evidência real — não o que o item planejava, o que de fato
existe hoje, apurado contra o código/dado real>

Decisões pendentes (se houver): <o que bloqueia o planejador até você resolver>

Origem: <de onde veio a ideia — documento, conversa, achado>
```

## Convenção de prefixo por tipo de item

Usar prefixos diferentes para não confundir categorias distintas de trabalho — por
exemplo (adaptar ao seu projeto):

- Maturidade de **processo/infraestrutura** (ex. `ING-xx` em `observatorio-niteroi`): só
  prioritário na medida do que o projeto realmente precisa operar — não acumular maturidade
  de plataforma por si só.
- **Conteúdo/fonte de dado** (ex. `FON-xx`): aplicar o teste da seção acima antes de
  priorizar.
- **Produto/experiência** (ex. `PROD-xx`): funcionalidade voltada a quem usa o projeto.

## Manter "Estado" atualizado

Um item sem "Estado" apurado contra a realidade é uma fila que mente por omissão — quem for
escolher a próxima tarefa não deve precisar ler histórico solto para saber o que já existe.

## Épico técnico que atravessa vários itens

Uma mudança arquitetural legítima (ex.: extrair uma camada, trocar um padrão em vários módulos)
não cabe num único contrato sem violar "um contrato, um item" (`FERRAMENTAS.md`), nem deve ser
forçada em pedaços artificiais sem coordenação entre eles. Padrão para esse caso:

- Abrir um **épico** no backlog (`### Épico <PREFIXO> | Nome`) cuja descrição funciona como
  documento-guia curto: a sequência pretendida e o motivo — não é um contrato, é só orientação
  para quem for planejar cada item dele.
- Cada item do épico continua sendo **um contrato próprio**, com objetivo único e verificável,
  critério de aceite e evidência — nunca combinar dois itens do mesmo épico num único contrato
  "para aproveitar a sessão" (mesma regra de sempre, `TEMPLATE_CONTRATO_TAREFA.md`, seção 1).
- Ordenar os itens por dependência real (o que precisa existir antes do próximo) e registrar
  essa ordem no "Estado" de cada item, não só na cabeça de quem planejou.
- Se um item do meio do épico revelar que o plano original não serve mais, isso é **decisão
  pendente** do próximo item — parar e pedir revisão do épico, não seguir a sequência original
  por inércia.
