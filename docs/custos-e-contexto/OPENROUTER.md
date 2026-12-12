# OpenRouter — custo, cache e contexto

> **Escopo:** uso do OpenRouter como provedor de modelos no Método IA Dev. Não define o papel
> de nenhuma ferramenta do kit nem as configurações específicas de OpenCode, Claude Code ou
> outro cliente. Essas orientações ficam para documentos próprios.
>
> **Fontes verificadas em:** 07/12/2026. Preço, TTL, modelos elegíveis e parâmetros mudam;
> revalidar os links oficiais da seção 12 antes de tomar uma decisão financeira relevante.

## 1. Decisões que todo projeto deve preservar

1. **Não existe memória documental permanente e gratuita do modelo.** Em uma API convencional,
   cada chamada é independente. Guardar uma sessão no cliente não faz o modelo conhecer para
   sempre os arquivos do projeto.
2. **Prompt cache pode reduzir custo e latência, mas não reduz a janela de contexto.** Tokens
   cacheados continuam fazendo parte do prompt e do limite de entrada do modelo.
3. **A primeira economia vem de enviar menos contexto, não de cachear mais contexto.** Ler um
   índice e recuperar só os trechos necessários costuma ser melhor do que carregar o acervo
   inteiro para obter desconto na segunda chamada.
4. **Cache não é banco de dados, RAG, treinamento nem garantia de retenção zero.** Privacidade e
   retenção são decisões separadas, tratadas na seção 10.
5. **Medir antes de otimizar.** Registrar tokens, cache e custo por tarefa; não inferir economia
   pela sensação de resposta rápida nem pelo nome do provedor.
6. **Não sacrificar qualidade para preservar cota.** A divisão planejador→executor→revisor e a
   escalada após duas falhas do executor barato continuam valendo. Uma sequência de tentativas
   baratas malsucedidas pode custar mais que uma execução adequada desde o início.

## 2. Modelo mental: disco, contexto e cache são coisas diferentes

| Camada | O que contém | O modelo recebe automaticamente? | Consome janela? |
|---|---|---:|---:|
| Repositório/disco | Código, documentos, dados e histórico local | Não | Só o que for lido/inserido no prompt |
| Histórico da sessão no cliente | Mensagens e, conforme o cliente, resumos/estado | Em geral, o cliente reenvia o necessário a cada chamada | Sim, quando reenviado |
| Prompt cache do provedor | Prefixo temporário reutilizável | O cliente ainda envia o prompt; o provedor pode reutilizar computação | **Sim** |
| Índice/RAG do cliente | Documentos e embeddings/chunks | Não; o cliente recupera trechos | Só os trechos recuperados |

Consequência prática: “o arquivo está acessível por uma ferramenta” não significa “o modelo já
leu o arquivo”; “o arquivo está cacheado” não significa “o arquivo deixou de ocupar contexto”.

## 3. Ordem recomendada de otimização

Aplicar nesta ordem evita pagar para acelerar um prompt que não deveria existir:

1. **Delimitar a tarefa e o contexto mínimo.** Um item, um contrato, caminhos explícitos.
2. **Limitar saída e raciocínio.** Pedir só a evidência necessária e usar esforço compatível com
   a tarefa, quando o modelo oferecer esse controle.
3. **Reutilizar prefixos estáveis.** Instruções e referências realmente recorrentes podem se
   beneficiar de prompt cache.
4. **Medir por tarefa concluída.** Incluir retries, compactações e chamadas auxiliares no custo.
5. **Rotear por custo efetivo e qualidade.** Não escolher apenas pelo menor preço nominal.
6. **Adotar RAG somente quando a leitura dirigida não bastar.** Retrieval reduz contexto, mas
   acrescenta infraestrutura, manutenção e risco de recuperar o trecho errado.

## 4. Contexto mínimo por padrão

### 4.1 Documentação estável e documentação de tarefa

- Manter regras permanentes curtas e estáveis. Não copiar backlog, histórico e relatórios
  completos para as instruções globais de todas as chamadas.
- Usar um índice documental para localizar fontes. O planejador consulta o índice e depois os
  trechos necessários; o executor recebe o contrato e caminhos exatos.
- No contrato, listar arquivos de leitura e, quando relevante, seções/linhas. Não anexar
  documentos inteiros “por precaução”.
- Usar busca e leitura parcial (`grep`, `rg`, `read` por intervalo ou equivalentes). Repetir uma
  leitura só quando o estado puder ter mudado ou a evidência anterior saiu do contexto.
- Não despejar logs enormes no prompt. Capturar o log completo em arquivo e enviar comando,
  código de saída, erro essencial e linhas pertinentes.
- Manter sessões novas por tarefa. Histórico longo aumenta entrada, compactações e risco de
  misturar escopos. Compactação é mecanismo de recuperação, não memória documental exata.

### 4.2 Quando retrieval/RAG faz sentido

Considerar somente quando o acervo for grande, a pergunta variar e a localização manual já
estiver custando muitas chamadas. O retrieval deve:

- recuperar poucos trechos com caminho, seção e versão;
- preservar a possibilidade de abrir o documento original;
- evitar transformar resumo recuperado em fonte primária;
- medir os tokens de indexação, retrieval e chamadas auxiliares, não só a chamada final.

Para repositórios com bom índice e tarefas delimitadas, busca textual + leitura parcial pode ser
mais barata e reproduzível que um índice vetorial.

## 5. Prompt cache sem falsas premissas

### 5.1 O que ele faz

Em provedores/modelos compatíveis, o provedor reutiliza parte da computação de um prefixo já
processado. Há duas formas gerais:

- **implícita/automática:** o provedor decide cachear, sem marcador no pedido;
- **explícita:** o cliente marca breakpoints, quando exigido pelo provedor/modelo.

Não copiar `cache_control`, TTL ou opções de um provedor para outro indiscriminadamente. Há
mínimos de tokens, custos de escrita, preços de leitura e tempos de vida diferentes. Uma chamada
única pode ficar mais cara quando a escrita no cache é cobrada e nunca há leitura posterior.

### 5.2 Como aumentar a chance de reutilização

- Manter no início, na mesma ordem, instruções, ferramentas e referências realmente estáveis.
- Colocar dados variáveis — pergunta, status do Git, data, diff e resultado de ferramenta — no
  final do prompt, fora do prefixo que se pretende reutilizar.
- Evitar alterações cosméticas, reordenação de tools e timestamps no prefixo estável.
- Reutilizar o mesmo modelo e provedor quando a estratégia depender de cache.
- Não inserir documentação volátil no prefixo. Uma pequena alteração inicial pode invalidar toda
  a reutilização seguinte.
- Não inflar o prefixo apenas para atingir um mínimo de cache. Cache com desconto ainda pode
  custar mais que um prompt menor sem cache.

### 5.3 Afinidade de provedor e `session_id`

O OpenRouter usa *sticky routing* para favorecer reutilização do cache. Na documentação
verificada:

- a afinidade é por conta, modelo e conversa;
- sem identificador explícito, a conversa é derivada das primeiras mensagens;
- `session_id` no corpo ou `x-session-id` no header fornece uma chave explícita, com até 256
  caracteres; o valor do corpo prevalece;
- `prompt_cache_key` pode ser usado como fallback por clientes que já o enviam;
- a sessão pegajosa expira após 60 minutos de inatividade, sem garantir que o cache do provedor
  dure o mesmo tempo;
- definir manualmente `provider.order` substitui a prioridade explícita e desativa o sticky
  routing descrito na documentação de cache.

Usar um identificador estável **para a mesma conversa/workflow**, não um ID global para tarefas
independentes. Não compartilhar entre projetos ou usuários dados que não deveriam ocupar a mesma
sessão lógica.

Exemplo conceitual para Chat Completions, sem marcador proprietário de cache:

```json
{
  "model": "<modelo-elegível>",
  "session_id": "<mesma-conversa>",
  "max_completion_tokens": 1200,
  "messages": [
    {
      "role": "system",
      "content": "<instruções-estáveis-e-mínimas>"
    },
    {
      "role": "user",
      "content": "<contexto-estático-realmente-reutilizado>"
    },
    {
      "role": "user",
      "content": "<tarefa-e-evidências-variáveis>"
    }
  ]
}
```

O exemplo não afirma que todo modelo aceita todos os campos nem que haverá cache hit. Confirmar
compatibilidade e medir `cached_tokens`.

## 6. Referência datada: Moonshot AI e outros provedores

Em 07/12/2026, a página oficial de prompt caching informava para **Moonshot AI**:

- caching automático, sem configuração adicional;
- escrita no cache sem custo;
- leitura cacheada a **0,25×** o preço normal da entrada.

Isso é uma fotografia datada, não uma promessa permanente nem uma regra para outro provedor.
Anthropic, OpenAI, Gemini, DeepSeek, Z.AI, Alibaba, Grok e Groq têm combinações diferentes de
cache automático/explícito, mínimo de tokens, TTL e preço de escrita/leitura. Antes de escolher:

1. abrir a página oficial de prompt caching;
2. conferir o provedor e o modelo exatos;
3. verificar se o cliente envia os marcadores exigidos, quando houver;
4. medir uma chamada inicial e uma repetição com o mesmo prefixo;
5. comparar custo total e qualidade, não apenas o multiplicador anunciado.

## 7. Roteamento, preço e limites de geração

### 7.1 Roteamento padrão

O roteamento padrão do OpenRouter considera preço efetivo — incluindo comportamento histórico de
cache e mistura de entrada/saída — além de throughput, latência, limites e confiabilidade. Ele
pode ser preferível a fixar o provedor mais barato nominalmente.

`provider.sort: "price"` prioriza preço; `provider.max_price` restringe endpoints por limites de
preço de prompt/completion/requisição/imagem. `max_price` não é um orçamento total garantido da
tarefa: retries e chamadas auxiliares continuam existindo, e uma requisição sem endpoint elegível
pode falhar. Registrar qualquer escolha manual de roteamento para avaliar seu efeito sobre cache,
qualidade e fallbacks.

Quantização e seleção por menor preço podem alterar qualidade. Não adotar essas opções como padrão
sem um teste representativo da tarefa e sem preservar os critérios de aceite.

### 7.2 Saída e raciocínio

- Definir `max_completion_tokens` (ou o campo suportado pela API/modelo) compatível com o
  entregável; não usar um limite arbitrariamente grande.
- Em tarefas mecânicas, avaliar esforço de raciocínio menor quando suportado. Planejamento,
  revisão e ambiguidade continuam exigindo o modelo/esforço adequado.
- Pedir formato conciso e evidências essenciais. O contrato deve exigir o que é necessário, não
  transcrição integral de logs ou documentos.
- Não cortar uma resposta necessária apenas para economizar output: reemitir e reparar JSON ou
  código incompleto também custa tokens.

## 8. Medição obrigatória por tarefa

O OpenRouter informa uso automaticamente nas respostas de Chat Completions e Responses. Na
documentação verificada, `usage: {include: true}` e `stream_options: {include_usage: true}` em
Chat Completions estavam depreciados e sem efeito; não depender deles.

Campos principais:

| API | Entrada | Cache lido | Cache escrito | Saída/raciocínio | Custo |
|---|---|---|---|---|---|
| Chat Completions | `prompt_tokens` | `prompt_tokens_details.cached_tokens` | `prompt_tokens_details.cache_write_tokens` | `completion_tokens`, `completion_tokens_details.reasoning_tokens` | `cost` |
| Responses | `input_tokens` | `input_tokens_details.cached_tokens` | `input_tokens_details.cache_write_tokens` | `output_tokens`, `output_tokens_details.reasoning_tokens` | `cost` |

Quando disponível, consultar `cache_discount` nos detalhes da geração. Não inventar zero quando o
campo estiver ausente: registrar “não informado”. Ausência de métrica não prova ausência de cache
ou de cobrança.

Registro mínimo por tarefa, agregando todas as chamadas quando possível:

```text
tarefa | modelo/provedor | entrada | cached_tokens | cache_write_tokens |
saída | reasoning_tokens | retries/chamadas auxiliares | custo | resultado
```

Comparar estratégias com tarefas e critérios de aceite equivalentes. Não comparar o preço de uma
execução aprovada com o de outra que falhou ou entregou menos evidência.

Projetos com volume suficiente de tarefas pagas podem acumular esse registro ao longo do tempo em
`docs/custos-e-contexto/TEMPLATE_HISTORICO_FINOPS.md` — uma linha por tarefa, revisada
periodicamente para decidir ajustes no método com evidência, não com impressão.

### 8.1 Streaming, cancelamento e chamadas múltiplas

- Uma stream cancelada pode perder o desconto de cache e ser cobrada pela entrada sem cache.
  Evitar cancelamentos desnecessários e medir exceções.
- Recursos agentivos/ferramentas do lado do roteador podem gerar várias chamadas upstream.
  Verificar `deferred_tools_details`, quando presente, e o custo total; os campos nativos podem
  representar só a última chamada. Ausência de evento final de uso não prova ausência de cobrança.
- Incluir compactações, retries e chamadas de warming do cliente no custo da sessão, mesmo quando
  a resposta de warming não entra no histórico.

## 9. Antipadrões proibidos

- Carregar todos os documentos na primeira chamada para “ensinar” o repositório ao modelo.
- Tratar `cached_tokens > 0` como aumento da janela máxima ou como memória permanente.
- Adicionar toda a documentação às instruções globais para melhorar cache hit rate.
- Reutilizar o mesmo `session_id` para conversas não relacionadas sem necessidade.
- Fixar provedor manualmente e presumir que o sticky routing continuará ativo.
- Presumir que cache é gratuito em qualquer provedor ou que a primeira escrita também terá
  desconto.
- Medir apenas a última chamada e esquecer retries, compactações, ferramentas e warming.
- Fazer uma terceira tentativa com o executor barato apenas porque seus tokens são mais baratos.
- Inserir segredos em um prefixo durável para facilitar sua reutilização.

## 10. Privacidade e retenção não são cache

Prompt cache, logs e política de retenção têm finalidades diferentes. Não deduzir prazo de
retenção, uso para treinamento ou ZDR a partir da existência de cache.

Quando o projeto exigir, avaliar `provider.data_collection: "deny"`, `provider.zdr: true` e as
configurações de privacidade da conta. Essas restrições podem reduzir endpoints elegíveis e mudar
preço, fallback e cache. Documentação sensível e segredos devem seguir as regras do projeto; não
se envia um segredo ao provedor apenas porque o prefixo será cacheado.

## 11. Checklist para projetos e tarefas

### Na instanciação do método

- [ ] Definir índice documental e regras globais curtas.
- [ ] Escolher modelos por papel e critérios de qualidade, não só por preço.
- [ ] Testar o modelo/provedor real com um prefixo repetido e registrar uso.
- [ ] Definir limite de saída e política de retries por papel.
- [ ] Definir privacidade/retenção antes de cachear documentação sensível.

### Antes de cada tarefa

- [ ] Delimitar arquivos e seções necessários no contrato.
- [ ] Não anexar acervo completo por padrão.
- [ ] Manter prefixo estável e dados variáveis no final.
- [ ] Usar `session_id` coerente quando a chamada direta se beneficiar de sticky routing.
- [ ] Definir saída/raciocínio compatíveis com o entregável.

### Depois da tarefa

- [ ] Registrar entrada, cache, saída, retries e custo total quando disponíveis.
- [ ] Verificar se houve economia real sem perda de qualidade.
- [ ] Ajustar contexto/modelo com base na evidência, não na expectativa.
- [ ] Revalidar a documentação oficial antes de alterar preço/TTL na documentação do método.

## 12. Fontes oficiais e política de atualização

- [Prompt Caching](https://openrouter.ai/docs/features/prompt-caching) — cache por provedor,
  sticky routing, `session_id`, métricas e cancelamento.
- [Provider Routing](https://openrouter.ai/docs/guides/routing/provider-selection) — roteamento
  padrão, ordenação, `max_price`, fallbacks e políticas de dados.
- [Usage Accounting](https://openrouter.ai/docs/cookbook/administration/usage-accounting) —
  campos de uso/custo e chamadas múltiplas.
- [Chat Completions](https://openrouter.ai/docs/api/api-reference/chat/create-a-chat-completion) —
  parâmetros efetivos da API.

Ao atualizar este documento, registrar a nova data de verificação e alterar somente afirmações
confirmadas nessas fontes. Não copiar preços de memória nem transformar comportamento de um
cliente específico em comportamento garantido do OpenRouter.
