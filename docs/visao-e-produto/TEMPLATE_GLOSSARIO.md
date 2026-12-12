# Template — Glossário de termos do domínio

> Não precisa nascer completo na gênese do projeto — abrir quando um termo mostrar ambiguidade
> real, e crescer a partir daí. Mover/manter em `docs/visao-e-produto/GLOSSARIO.md`, citado em
> `docs/README.md`.
>
> Existe para resolver, por escrito, o que a regra "semântica de campos" de
> `TEMPLATE_REGRAS_PROJETO.md` (seção 3) já cobra em prosa: não presumir o significado de um
> termo, campo ou nome só pela aparência. Um termo usado de dois jeitos diferentes em
> contrato, backlog e conversa com o usuário é o tipo de erro que só aparece tarde — quando já
> virou retrabalho ou dado comparado errado.

## Quando abrir uma entrada

- Um termo tem mais de um significado possível no projeto (ex.: "ativo" é um registro
  cadastral ou um estado operacional — qual é, aqui?).
- Um termo do domínio diverge do nome técnico usado no código/dado (ex.: o usuário chama de
  "camada", o banco chama de "dataset" — registrar os dois e qual é o termo oficial a partir
  de agora).
- Um termo antigo foi abandonado em favor de outro — registrar o termo banido para que não
  volte a aparecer em contrato ou item de backlog novo.

## Formato

| Termo canônico | Significado exato neste projeto | Termos legados/banidos | Onde se aplica |
|---|---|---|---|
| `<termo>` | `<definição precisa — a que vale aqui, não a de dicionário>` | `<termo antigo, se houver>` | `<contrato / backlog / nome de campo / UI>` |

## Regras de uso

1. **Um termo, uma entrada.** Se dois termos parecem sinônimos mas um dia puderem significar
   coisas diferentes, são duas entradas — não force uma linha só para economizar espaço.
2. **Termo banido não é detalhe histórico.** Se um contrato ou item de backlog novo usar um
   termo da coluna "banido", é o mesmo tipo de erro que usar uma fonte não verificada: marcar
   e corrigir antes de seguir, não deixar passar por "já se falava assim antes".
3. **Dúvida sobre o significado de um termo no meio de uma tarefa é BLOQUEIO**, igual a
   qualquer outra ambiguidade do contrato (`TEMPLATE_CONTRATO_TAREFA.md`, seção 4) — perguntar
   e registrar a resposta aqui, não resolver sozinho e seguir.
4. **Cresce pelo uso real.** Um termo fica confuso numa tarefa real — não por tentar antecipar
   todo o vocabulário possível do domínio antes de precisar dele.
