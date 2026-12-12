# 🏛️ Projeto Digna - Economia Solidária

**Status:** Sprint 17 em andamento
**Última atualização:** 12/12/2026
**Documentação completa:** [docs/README.md](docs/README.md)

**Método de trabalho:** copiado de `metodo-ia-dev` na versão `1.3.0` (12/12/2026). Fluxo e
regras obrigatórias em [REGRAS_PROJETO.md](REGRAS_PROJETO.md), [BACKLOG.md](BACKLOG.md) e
[FERRAMENTAS.md](FERRAMENTAS.md). O fluxo anterior, orientado a um único agente OpenCode via
`start_session.sh`/`process_task.sh`/`conclude_task.sh`/`end_session.sh`, foi arquivado em
[docs/archive/legado_workflow_opencode/](docs/archive/legado_workflow_opencode/) — não é mais o
processo vigente; consulte-o só como referência histórica.

---

## 🚀 COMEÇAR AQUI

### Para Desenvolvedores/Contribuidores:
```bash
# 1. Clonar e configurar
git clone [repositório]
cd digna-workspace

# 2. Ler as regras do projeto e o backlog
cat REGRAS_PROJETO.md
cat BACKLOG.md

# 3. Abrir uma tarefa nova a partir do backlog, seguindo o contrato do método
#    (um contrato por item, com gate humano antes da execução)
cat docs/workflow/TEMPLATE_INICIO_SESSAO_TAREFA.md
ls docs/contratos/   # ex.: ING-00.md — bootstrap de lint/segredo/CI, ainda em rascunho

# 4. Executar testes
run ./run_tests.sh
```

> O primeiro item do backlog (`ING-00`, em `docs/contratos/ING-00.md`) instala os gates de
> qualidade (lint/complexidade, scan de segredo, auditoria de dependências, CI de PR) que o
> projeto ainda não tinha. Nenhum outro contrato de código deveria ser priorizado antes dele.

### Para Usuários/Implementadores:
```bash
# Ver documentação de deploy
cat docs/deployment/QUICK_DEPLOY.md

# Executar testes
cd modules && ./run_tests.sh

# Iniciar sistema
cd modules/ui_web && go run main.go
```

---

## 📁 ESTRUTURA DO PROJETO

```
digna-workspace/
├── modules/                    # Módulos Go do sistema
│   ├── core_lume/             # Domínio e serviços centrais
│   ├── ui_web/                # Interface web (HTMX + Go)
│   ├── legal_facade/          # Facade jurídica (✅ dossiês, atas, etc.)
│   └── [outros módulos]/
├── docs/                      # ✅ Documentação organizada
│   ├── README.md              # Documentação principal
│   ├── deployment/            # Guias de deploy
│   ├── analysis/              # Análises e estudos
│   ├── task_conclusions/      # Conclusões de tarefas
│   ├── testing/               # Relatórios de testes
│   ├── task_prompts/          # Prompts de tarefas
│   ├── learnings/             # Aprendizados consolidados
│   ├── skills/                # Skills específicas do projeto
│   └── templates/             # Templates para desenvolvimento
├── work_in_progress/          # ✅ Trabalho em andamento
│   ├── current_session/       # Sessão atual
│   ├── tasks/                 # Tarefas ativas
│   ├── archive/               # Histórico completo
│   └── task_template/         # Template padronizado
├── scripts/                   # Scripts de automação
│   ├── workflow/              # Fluxo de trabalho (✅ links simbólicos na raiz)
│   ├── tools/                 # Ferramentas auxiliares
│   ├── dev/                   # Desenvolvimento (✅ run_tests.sh link)
│   ├── deployment/            # Configuração e deploy
│   └── testing/               # Testes e qualidade
└── data/                      # Dados (não versionado)
```

---

## 🎯 STATUS ATUAL

### ✅ Funcionalidades Implementadas:
- **Sistema completo de economia solidária**
- **Gestão de membros e trabalho**
- **Rateio social proporcional**
- **PDV (Ponto de Venda)**
- **Fluxo de caixa**
- **Orçamento e planejamento**
- **Facade jurídica** (dossiês, atas, formalização)
- **Interface web com HTMX**
- **Testes unitários e E2E**

### 🔄 Em Desenvolvimento (Sprint 17):
- Melhorias na experiência do usuário
- Otimizações de performance
- Documentação expandida
- Integrações adicionais

### 📈 Próximos Passos:
- Ver `docs/NEXT_STEPS.md` para backlog completo
- Consultar `docs/learnings/` para aprendizados recentes

---

## 🔧 TECNOLOGIAS

### Backend:
- **Go** (Golang) - Linguagem principal
- **SQLite** - Banco de dados por entidade (soberania de dados)
- **HTMX** - Interatividade no frontend
- **Tailwind CSS** - Estilização

### Padrões Arquiteturais:
- **Domain-Driven Design** (DDL adaptado)
- **Clean Architecture** (camadas separadas)
- **Event Sourcing** (para auditoria)
- **CQRS** (leitura/escrita separadas onde aplicável)

### Princípios de Design:
- **Soberania de dados** (um banco por entidade)
- **Anti-float** (nunca usar float para valores financeiros)
- **Exit power** (usuário sempre tem controle)
- **Transparência radical** (tudo auditável)

---

## 📚 DOCUMENTAÇÃO COMPLETA

### Guias Principais:
- **[docs/README.md](docs/README.md)** - Documentação detalhada
- **[docs/QUICK_REFERENCE.md](docs/QUICK_REFERENCE.md)** - Referência rápida
- **[docs/ANTIPATTERNS.md](docs/ANTIPATTERNS.md)** - O que NÃO fazer
- **[docs/NEXT_STEPS.md](docs/NEXT_STEPS.md)** - Backlog e próximos passos

### Específicos:
- **Deploy:** `docs/deployment/` - Guias de implantação
- **Análises:** `docs/analysis/` - Estudos e decisões
- **Testes:** `docs/testing/` - Relatórios e guias
- **Aprendizados:** `docs/learnings/` - Lições do desenvolvimento

### Fluxo de Trabalho:
- **Nova estrutura:** `docs/NOVA_ESTRUTURA_WORKFLOW.md`
- **Scripts:** `scripts/workflow/` - Automação completa

---

## 🤝 CONTRIBUIÇÃO

### Processo de Desenvolvimento (método `metodo-ia-dev` v1.3.0):
1. **Escolha um item:** `BACKLOG.md`, um único item por vez.
2. **Contrato:** planejador escreve o contrato completo em `docs/contratos/` (8 campos,
   `docs/contratos/TEMPLATE_CONTRATO_TAREFA.md`) e **para**, aguardando aprovação explícita.
3. **Implementação:** só após aprovação, seguindo exatamente o contrato e os padrões em
   `docs/QUICK_REFERENCE.md`.
4. **Testes:** comandos exatos da seção 5 do contrato; `cd modules && ./run_tests.sh` continua
   válido para a suíte geral.
5. **Revisão a frio:** sessão nova, sem o histórico da execução, registra veredito na seção 9
   do contrato.
6. **Branch + PR + CI:** merge só com CI verde e veredito `APROVADO`/`APROVADO COM RESSALVAS`.

### Padrões Importantes:
- ✅ **Seguir antipadrões** em `docs/ANTIPATTERNS.md`
- ✅ **Usar analyze_patterns.sh** para referências
- ✅ **Implementar testes** para novas funcionalidades
- ✅ **Documentar aprendizados** ao concluir

### Canais de Apoio:
- Issues no repositório
- Documentação em `docs/`
- Aprendizados consolidados em `docs/learnings/`

---

## 📞 SUPORTE E CONTATO

### Problemas Comuns:
- **Configuração:** Ver `docs/deployment/QUICK_DEPLOY.md`
- **Desenvolvimento:** Consultar `docs/QUICK_REFERENCE.md`
- **Fluxo:** Ler `docs/NOVA_ESTRUTURA_WORKFLOW.md`

### Links Úteis:
- [Documentação completa](docs/)
- [Referência rápida](docs/QUICK_REFERENCE.md)
- [Próximos passos](docs/NEXT_STEPS.md)
- [Aprendizados recentes](docs/learnings/)

---

**Nota:** Esta é uma visão geral. Para documentação completa, acesse [docs/README.md](docs/README.md).

**Licença:** Economia Solidária - Uso livre para comunidades e cooperativas.