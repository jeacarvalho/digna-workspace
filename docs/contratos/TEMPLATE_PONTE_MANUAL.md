# Template — Ponte manual (.sh → execução local → .txt)

> Para ferramentas sem acesso à sua máquina (Copilot, Gemini, e qualquer outra chat-only).
> Você funciona como "agente" delas: a ferramenta escreve o que precisa saber e fazer, você
> executa, e devolve o resultado exato. Isto não é um script de automação — é o protocolo
> que as duas partes seguem.

## O que a ferramenta deve te entregar, a cada rodada

Um **único** arquivo `.sh`, completo e autocontido, que você consegue rodar sem editar.
Regras que a ferramenta deve seguir ao escrevê-lo:

1. **Autocontido.** Não presume nenhum estado de uma rodada anterior além do que você
   reportou de volta. Se precisa saber algo do repositório, o próprio `.sh` descobre
   (ex.: `git status`, `cat arquivo`), não assume.
2. **Somente leitura por padrão.** Só grava/altera arquivo quando a tarefa exigir
   explicitamente escrita — e nesse caso, lista no início do script exatamente quais
   arquivos serão tocados.
3. **Sem interação.** Nenhum prompt que espera resposta no terminal — você só roda e
   espera terminar. Nada de `read` esperando input, nada de editor interativo.
4. **Sempre grava a saída em um `.txt` com nome previsível** (ex.: `saida_<tarefa>.txt`),
   incluindo stdout, stderr e código de saída de cada comando relevante — não só o que
   "deu certo".
5. **Nunca pede ação destrutiva ou irreversível** (`rm -rf`, `git push --force`,
   `git reset --hard`, apagar branch) sem te avisar explicitamente nisso e esperar
   confirmação separada, fora do `.sh` automático.

## O que você faz

1. Lê o `.sh` antes de rodar — mesma regra de qualquer comando que uma IA te entrega.
2. Roda.
3. Devolve o `.txt` gerado, **completo, sem editar**. Se algo falhou, devolve mesmo
   assim — a ferramenta precisa do erro real, não de um resumo seu.

## Limitações a ter em mente

- A ferramenta não vê nada entre rodadas a não ser o que está no `.txt` que você manda.
  Não presuma que ela "lembra" o estado do repositório.
- Isso tem fricção (round-trip manual) — reservar para tarefas onde essa demora é
  aceitável, não para iteração rápida/visual (ver `FERRAMENTAS.md`).
- Se o `.sh` pedir algo fora do escopo do contrato da tarefa (`TEMPLATE_CONTRATO_TAREFA.md`),
  trate como qualquer outro **BLOQUEIO**: não rode, devolva a objeção.
