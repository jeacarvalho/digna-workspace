# Template — REGRAS_PROJETO.md

> Preencher e mover para a raiz do projeto como `REGRAS_PROJETO.md`. São as regras que
> **não podem ser quebradas** — citadas pelo nome/número em todo contrato de tarefa
> (`docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`, seção 3).
>
> As categorias abaixo são **exemplos**, vindos de um projeto real
> (`observatorio-niteroi`) onde se mostraram necessárias — não é checklist obrigatório.
> Substitua, remova ou adicione o que o seu projeto precisa.

## 1. Propósito do projeto

<O que o projeto é, para quem, e qual problema resolve — uma ou duas frases.>

## 2. Stack e diretórios

- **Diretório raiz:** `<caminho>`
- **Linguagem/stack:** <...>
- **Banco de dados (se houver):** <... — versionado ou não?>
- **Comandos de validação obrigatórios antes de qualquer commit:** <lista exata — inclua: teste
  unitário com relatório de cobertura e limiar mínimo, se houver; lint/análise estática com
  regras de tamanho de função e complexidade ciclomática, quando a stack oferecer; detector de
  duplicação de código, quando a stack oferecer; scan de segredo/credencial; e auditoria de
  vulnerabilidade de dependências, quando a stack oferecer (ver regras de qualidade verificável
  e de segurança na seção 3)>
- **Classificação de confidencialidade do repositório:** <público / interno / sensível (dados
  pessoais, segredo comercial, saúde, financeiro, etc.) — preenchida na gênese do projeto,
  revisada se o escopo mudar. Define os provedores/planos elegíveis para tarefas deste projeto
  (ver regra na seção 3 e `FERRAMENTAS.md`).>
- **Provedores/planos elegíveis para este repositório:** <lista ou política — ex. "sem endpoint
  gratuito que retenha/treine com os dados; exigir ZDR/`data_collection: deny` quando disponível
  para repositório sensível"; nunca inferir elegibilidade só pelo preço.>

## 3. Regras metodológicas (numeradas — citar pelo número nos contratos)

Exemplos de categorias que já se mostraram úteis em outro projeto; adaptar:

- **Firewall de fontes:** usar só fontes públicas verificáveis; nunca inventar URL, número
  ou estatística; marcar explicitamente o que não foi validado.
- **Rastreabilidade:** insumos brutos relevantes devem ter proveniência registrada (hash,
  data, origem).
- **Chave de identidade/território:** normalizar identificadores (nome, código) sem
  descarte silencioso quando não casarem.
- **Entrega verificável:** funcionalidade sem dado real, verificável e reproduzível não
  conta como entrega concluída.
- **Ponta a ponta antes de largura:** validar um caso completo antes de replicar para
  todos.
- **Semântica de campos:** não presumir significado só pelo nome da coluna/campo; verificar
  definição e unidade. Termo com mais de um significado possível, ou divergente entre domínio
  e código/dado, vai para `docs/visao-e-produto/GLOSSARIO.md` (`TEMPLATE_GLOSSARIO.md`).
- **Independência de IA generativa no caminho crítico (se aplicável):** funcionalidades
  essenciais devem funcionar com qualquer integração de LLM desligada.
- **Clean Code e SOLID em todo código novo ou alterado, sem abstração especulativa:** nomes que
  revelam intenção, funções e métodos pequenos e coesos, responsabilidade única por
  função/classe/módulo, baixo acoplamento, alta coesão, sem duplicação relevante — e os cinco
  princípios SOLID aplicados conforme a linguagem/paradigma da stack (adaptar o que não se
  aplicar diretamente, ex.: linguagens sem classes). Isso não autoriza sobreengenharia: SOLID
  vale para reduzir acoplamento que já existe no código tocado, não para antecipar extensão
  hipotética — a Navalha de Occam do contrato (`TEMPLATE_CONTRATO_TAREFA.md`, seção 1) prevalece
  sobre aplicar os cinco princípios por obrigação. O revisor aponta interface com uma única
  implementação, factory sem variação real ou camada extra sem necessidade presente como
  violação desta regra, não como zelo. Regra padrão do método (`metodo-ia-dev`); não remover
  sem registrar o motivo aqui.
- **Cobertura de testes unitários proporcional ao risco:** todo código novo ou alterado em
  lógica de negócio, cálculo, parsing, integração ou decisão exige teste unitário que cubra o
  comportamento novo e os casos de borda relevantes. Bugfix: o teste deve reproduzir o defeito
  antes da correção (vermelho→verde), não só validar o comportamento novo — é a forma mais
  valiosa de teste de regressão e não é opcional só porque a correção parece pequena. A
  cobertura de linhas/branches do código alterado não pode regredir frente à baseline anterior
  (medida e registrada na seção 2 do contrato da tarefa); defina aqui o limiar mínimo de
  cobertura do projeto, se houver, e o comando que o mede (ver seção 2). Regra padrão do método
  (`metodo-ia-dev`); não remover sem registrar o motivo aqui.
- **Qualidade de código verificável por ferramenta, não só por leitura:** Clean Code e SOLID
  (regra anterior) não bastam como promessa em prosa do executor/revisor — o projeto configura
  lint/análise estática com regras de tamanho de função e complexidade ciclomática e, quando a
  stack oferecer, um detector de duplicação de código. O(s) comando(s) entram na lista
  obrigatória da seção 2 e na validação de todo contrato que crie ou altere código. Regra
  padrão do método (`metodo-ia-dev`); não remover sem registrar o motivo aqui.
- **Segredo: scan em todo commit, sem exceção e sem aceitação de risco:** scan de
  segredo/credencial (ex. `gitleaks` ou equivalente da stack) é obrigatório antes de **todo**
  commit deste projeto, sem exceção por tamanho de tarefa ou tipo de arquivo — documentação e
  arquivo de configuração também vazam segredo. Achado de segredo é sempre **BLOQUEIO**: não há
  decisão de aceitar o risco de um segredo exposto, só remoção/rotação antes de comitar. Regra
  padrão do método (`metodo-ia-dev`); não remover sem registrar o motivo aqui.
- **Vulnerabilidade de dependência: separar por origem antes de bloquear:** auditoria de
  vulnerabilidade de dependências (ex. `npm audit`, `pip-audit`, `govulncheck`, ou equivalente da
  stack) é obrigatória quando a ferramenta estiver disponível. Achado de severidade alta/crítica
  **introduzido ou agravado por esta tarefa** é **BLOQUEIO** da tarefa até correção. Achado
  **pré-existente e fora do escopo desta tarefa** não bloqueia esta tarefa — só o
  planejador/humano decide aceitar o risco, registrando nesta seção uma linha com o pacote, a
  severidade, o dono e o prazo (ou abrindo item de backlog com prazo); o executor nunca aceita
  esse risco por conta própria, só reporta e aplica a decisão já registrada quando o contrato já
  tiver resolvido o caso. Regra padrão do método (`metodo-ia-dev`); não remover sem registrar o
  motivo aqui.
- **Dependência nova só por decisão nomeada no contrato:** adicionar pacote/biblioteca/serviço ao
  manifesto ou lockfile é decisão de arquitetura e de cadeia de suprimentos, não do executor. Só
  é permitida quando o contrato da tarefa (seção 2) nomear exatamente o pacote, a versão e o
  registro/fonte verificados pelo planejador. Dependência não nomeada no contrato — inclusive um
  nome plausível que o executor "lembrou" ou que um modelo sugeriu sem checar o registro real —
  é **BLOQUEIO**: não instalar, perguntar. Preferir o que já está no projeto ou na biblioteca
  padrão da linguagem antes de propor dependência nova. Regra padrão do método (`metodo-ia-dev`);
  não remover sem registrar o motivo aqui.
- **Integridade dos gates — config e teste existentes são somente leitura por padrão:** arquivo
  de configuração de lint/complexidade/duplicação/cobertura/scan de segredo, e teste já
  existente, não entram na lista de "arquivos que o executor pode criar ou alterar" (contrato,
  seção 2) por padrão, mesmo quando a tarefa toca o mesmo módulo. Alterá-los exige autorização
  nominal no contrato, com motivo registrado ali. Remover, pular (`skip`/`xfail`) ou enfraquecer
  um teste existente para fazer a validação passar é proibido sem essa autorização explícita —
  vale para qualquer supressão de alerta (`eslint-disable`, `# noqa`, `// nolint`, `# nosec`,
  `# gitleaks:allow` ou equivalente): nenhuma supressão nova sem justificativa registrada no
  contrato. Regra padrão do método (`metodo-ia-dev`); não remover sem registrar o motivo aqui.
- **Confidencialidade decide o provedor; custo não decide confidencialidade:** a classificação
  da seção 2 restringe quais ferramentas/modelos/planos são elegíveis para tarefa deste
  repositório, antes de qualquer critério de custo/quota de `FERRAMENTAS.md`. Repositório
  sensível não usa endpoint gratuito nem plano que retenha/treine com os dados, mesmo sendo a
  opção mais barata ou disponível. Na dúvida sobre a política de retenção de um provedor, tratar
  como não elegível até confirmar. Regra padrão do método (`metodo-ia-dev`); não remover sem
  registrar o motivo aqui.

## 4. Regras de engenharia e edição

- <Convenções de nome de arquivo, sincronização entre arquivos que precisam ficar
  idênticos, o que evitar ao editar via script, etc.>
- Clean Code e SOLID (ver regra da seção 3) valem como convenção de edição: ao tocar uma função
  ou classe, deixá-la pelo menos tão legível e coesa quanto estava — sem expandir o escopo da
  tarefa só para refatorar algo não relacionado.

## 5. Arquivos/repositórios somente leitura

<Repositórios irmãos, ou partes do próprio repositório, que não devem ser alterados por
uma tarefa deste projeto.>
