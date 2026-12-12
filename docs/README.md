# 📚 Documentação Completa - Projeto Digna

**Última atualização:** 12/12/2026
**Status do projeto:** Sprint 17 em andamento

---

## ⚙️ MÉTODO DE TRABALHO (vigente a partir de 12/12/2026)

O fluxo de tarefas deste projeto segue `metodo-ia-dev` (v1.3.0). As pastas abaixo são a fonte
viva do processo — tudo neste `docs/README.md` abaixo delas é documentação do **produto**, não
do processo:

| Onde | Para quê |
|---|---|
| [`REGRAS_PROJETO.md`](../REGRAS_PROJETO.md) | Regras não-quebráveis, citadas por número em todo contrato — substitui `05_ai/01_constitution.md` e `04_governance/governance.md` como fonte de regra obrigatória. |
| [`BACKLOG.md`](../BACKLOG.md) | Backlog único, formato épico/item, com "Estado" reapurado contra a realidade. |
| [`FERRAMENTAS.md`](../FERRAMENTAS.md) | Seleção de ferramenta/modelo por papel (planejador/executor/revisor). |
| [`contratos/`](contratos/) | Um contrato executável de 8 campos por item de backlog (ex.: `ING-00.md`). |
| [`workflow/`](workflow/) | Prompt de início de sessão por tarefa. |
| [`visao-e-produto/`](visao-e-produto/) | Templates de gênese, regras, backlog e glossário do método. |
| [`custos-e-contexto/`](custos-e-contexto/) | OpenRouter, FinOps e observações datadas de ferramentas. |
| [`archive/legado_workflow_opencode/`](archive/legado_workflow_opencode/) | Fluxo anterior (um agente OpenCode + scripts `start_session.sh` etc.) — histórico, não mais vigente. |

As pastas numeradas abaixo (`01_project/` a `07_testing/`) e os demais documentos deste índice
continuam como documentação de produto/arquitetura — não como processo de tarefa.

---

## 🎯 VISÃO GERAL

O **Projeto Digna** é um sistema completo de economia solidária desenvolvido em Go, com foco em soberania de dados, transparência radical e autogestão. O sistema implementa todos os aspectos necessários para uma organização de economia solidária funcionar de forma autônoma e democrática.

### Princípios Fundamentais:
1. **Soberania de dados** - Cada entidade tem seu próprio banco SQLite
2. **Transparência radical** - Todas as transações são auditáveis publicamente
3. **Exit power** - Usuários sempre têm controle total sobre seus dados
4. **Anti-float** - Valores financeiros sempre em centavos (int64)
5. **Autogestão** - Decisões coletivas documentadas e auditáveis

---

## 📁 ESTRUTURA DA DOCUMENTAÇÃO

### 📋 Guias Essenciais (Comece aqui)
- **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** - Referência rápida de arquitetura e padrões
- **[ANTIPATTERNS.md](ANTIPATTERNS.md)** - Padrões problemáticos a evitar
- **[NEXT_STEPS.md](NEXT_STEPS.md)** - Backlog e próximos passos do projeto
- **[NOVA_ESTRUTURA_WORKFLOW.md](NOVA_ESTRUTURA_WORKFLOW.md)** - Novo fluxo de trabalho organizado

### 🚀 Implantação e Configuração
- **[deployment/QUICK_DEPLOY.md](deployment/QUICK_DEPLOY.md)** - Deploy rápido em 5 minutos

### 🔍 Análises e Decisões
- **[analysis/ANALISE_FLUXO_AGENTES.md](analysis/ANALISE_FLUXO_AGENTES.md)** - Análise do fluxo com agentes
- **[analysis/FLUXO_AGENTES_ATUALIZADO.md](analysis/FLUXO_AGENTES_ATUALIZADO.md)** - Fluxo atualizado
- **[analysis/IMPROVEMENTS_SUMMARY.md](analysis/IMPROVEMENTS_SUMMARY.md)** - Resumo de melhorias

### 📝 Conclusões de Tarefas
- **[task_conclusions/TASK_CONCLUSION.md](task_conclusions/TASK_CONCLUSION.md)** - Conclusão: bugs no fluxo de caixa
- **[task_conclusions/TASK_CONCLUSION_DOCKER.md](task_conclusions/TASK_CONCLUSION_DOCKER.md)** - Conclusão: Docker e produção

### 🧪 Testes e Qualidade
- **[testing/TEST_E2E_REPORT.md](testing/TEST_E2E_REPORT.md)** - Relatório de testes end-to-end

### 🎯 Prompts de Tarefas
- **[task_prompts/legal_dossier_generation.md](task_prompts/legal_dossier_generation.md)** - Geração de dossiê jurídico

### 📚 Aprendizados Consolidados
- **[learnings/](learnings/)** - Todos os aprendizados organizados por data

### 🛠️ Skills Específicas
- **[skills/](skills/)** - Conjuntos de instruções para tarefas específicas

### 📋 Templates
- **[templates/](templates/)** - Templates para desenvolvimento

### 📦 Arquivo Histórico
- **[archive/](archive/)** - Documentação histórica

---

## 🏗️ ARQUITETURA DO SISTEMA

### Módulos Implementados:
```
modules/
├── core_lume/              # Domínio e serviços centrais
│   ├── internal/domain/    # Entidades de domínio (Member, Ledger, etc.)
│   ├── internal/service/   # Serviços de aplicação
│   └── internal/repository # Repositórios e interfaces
├── ui_web/                 # Interface web principal
│   ├── internal/handler/   # Handlers HTTP (Member, Supply, Legal, etc.)
│   ├── templates/          # Templates HTML (*_simple.html)
│   └── main.go             # Ponto de entrada
├── legal_facade/           # Facade jurídica
│   ├── internal/document/  # Geração de documentos (Formalization, Statute)
│   └── pkg/document/       # API pública
├── lifecycle/              # Gerenciamento de ciclo de vida e banco central
├── accountant_dashboard/   # Dashboard contábil
├── budget/                 # Orçamento e planejamento
├── cash_flow/              # Fluxo de caixa
├── distribution/           # Distribuição de sobras
├── integrations/           # Integrações externas
├── pdv_ui/                 # Ponto de Venda (PDV)
├── supply/                 # Compras e estoque
├── reporting/              # Relatórios (⚠️ Implementação básica)
├── sync_engine/            # Sincronização (⚠️ Implementação básica)
└── integration_test/       # Testes de integração
```

### ⚠️ Modularização Pendente:
Algumas funcionalidades foram implementadas de forma distribuída e precisam ser modularizadas:

**1. `member_management` (BACKLOG)**
- **Status:** Funcionalidade espalhada entre `core_lume` (domínio) e `ui_web` (UI)
- **Problema:** Não existe módulo dedicado - viola SRP
- **Solução:** Criar módulo separado movendo:
  - `core_lume/internal/domain/member.go` → `member_management/internal/domain/`
  - `core_lume/internal/service/member_service.go` → `member_management/internal/service/`
  - `ui_web/internal/handler/member_handler.go` → usar novo módulo
- **Prioridade:** ALTA

**2. `reporting` (BACKLOG)**
- **Status:** Módulo existe mas com funcionalidade mínima
- **Implementado:** Cálculo básico de sobras (`pkg/surplus/`)
- **Faltando:** 
  - Handlers no `ui_web` para relatórios
  - Templates HTML
  - Exportação PDF/CSV/Excel
  - Relatórios específicos (mensal, anual, por membro)
- **Prioridade:** MÉDIA

**3. `sync_engine` (BACKLOG)**
- **Status:** Módulo existe mas isolado
- **Implementado:** Troca intercooperativa e rastreamento delta
- **Faltando:**
  - Handler no `ui_web` para interface
  - Integração com outros módulos
  - Sincronização bidirecional
  - Conexão com serviços cloud
- **Prioridade:** MÉDIA

### 📋 Detalhes do Backlog:
Ver `docs/NEXT_STEPS.md` para backlog completo de modularização.

### Padrões Técnicos:
1. **Handlers HTTP:** Estendem `BaseHandler`, usam HTMX para interatividade
2. **Templates:** `*_simple.html` com Tailwind CSS, cache-proof
3. **Banco de dados:** SQLite por entidade, sem JOINs entre bancos
4. **Validação:** SHA256 para integridade de documentos
5. **Testes:** >90% cobertura, testes unitários e E2E

---

## 🔄 FLUXO DE DESENVOLVIMENTO

> Substituído em 12/12/2026 pelo ciclo planejador → executor → revisor de `metodo-ia-dev`. A
> sequência de scripts abaixo (`start_session.sh` etc.) é histórica — ver
> [`archive/legado_workflow_opencode/`](archive/legado_workflow_opencode/). `work_in_progress/`
> continua existindo como histórico de sessões do fluxo anterior; novas tarefas não abrem mais
> pasta própria ali, elas abrem um contrato em `docs/contratos/`.

### Fluxo vigente:
```
1. Escolher um item em BACKLOG.md
2. Planejador escreve docs/contratos/<ID>.md (TEMPLATE_CONTRATO_TAREFA.md, 8 campos)
3. PARAR — aguardar aprovação explícita
4. Executor roda exatamente o contrato aprovado
5. Validação pelos comandos da seção 5 do contrato
6. Revisor frio (sessão nova) registra veredito na seção 9 do contrato
7. Branch + PR + CI; merge só com CI verde e veredito APROVADO/APROVADO COM RESSALVAS
8. Atualizar "Estado" do item em BACKLOG.md no mesmo PR do merge
```

### Validações Obrigatórias:
- ✅ Handler registrado no `main.go` (para features UI)
- ✅ Testes unitários implementados, cobertura sem regressão (`REGRAS_PROJETO.md`, seção 2)
- ✅ Lint/complexidade, scan de segredo e auditoria de dependências (via `ING-00`, quando concluído)
- ✅ Smoke test / E2E executado quando aplicável
- ✅ Documentação atualizada

---

## 🎨 DESIGN SYSTEM

### Paleta de Cores (Soberania e Suor):
- `#2A5CAA` - Azul soberania (botões principais)
- `#4A7F3E` - Verde suor (indicadores sucesso)
- `#F57F17` - Laranja energia (alertas/destaques)
- `#F9F9F6` - Fundo
- `#212121` - Texto

### Componentes UI:
- **Headers:** Logo Digna + navegação
- **Forms:** HTMX com validação em tempo real
- **Tables:** Responsivas com ações inline
- **Cards:** Para dashboards e resumos
- **Alerts:** Feedback contextualizado

---

## 🔒 SEGURANÇA E CONFORMIDADE

### Princípios de Segurança:
1. **Dados soberanos:** Cada entidade controla seus dados
2. **Auditoria completa:** Todas as transações com hash SHA256
3. **Transparência:** Documentos públicos auditáveis
4. **Consentimento:** Ações sempre com confirmação explícita

### Conformidade:
- **CADSOL:** Sistema compatível com Cadastro de Decisões Soberanas
- **SPED:** Exportação para sistemas fiscais governamentais
- **LGPD:** Privacidade por design, dados minimizados

---

## 🧪 TESTES E QUALIDADE

### Suíte de Testes:
- **Unitários:** >90% cobertura, focados em lógica de negócio
- **Integração:** Testes entre módulos
- **E2E:** Testes completos do sistema
- **Performance:** Testes de carga e stress

### Execução:
```bash
# Todos os testes
cd modules && ./run_tests.sh

# Testes específicos
go test -v ./modules/ui_web/...

# Smoke test
./scripts/dev/smoke_test_new_feature.sh "Descrição" "/rota"
```

### Relatórios:
- Ver `docs/testing/` para relatórios completos
- Métricas coletadas automaticamente pelo fluxo de trabalho

---

## 📈 ROADMAP E EVOLUÇÃO

### Sprint Atual (17):
- Melhorias na experiência do usuário
- Otimizações de performance
- Expansão da documentação
- Novas integrações

### Próximas Sprints:
- Ver `docs/NEXT_STEPS.md` para backlog detalhado
- Priorização baseada em feedback da comunidade

### Metas de Longo Prazo:
1. **Escalabilidade:** Suporte a milhares de entidades
2. **Internacionalização:** Múltiplos idiomas e moedas
3. **Mobile:** Aplicativo nativo para dispositivos móveis
4. **Federação:** Comunicação entre instâncias Digna

---

## 🤝 CONTRIBUIÇÃO

### Como Contribuir:
1. **Estudar a documentação:** Comece por `QUICK_REFERENCE.md` e por `../REGRAS_PROJETO.md`
2. **Seguir o fluxo:** Um contrato por item de `../BACKLOG.md`, em `docs/contratos/`
3. **Respeitar padrões:** Consulte `ANTIPATTERNS.md`
4. **Documentar:** Aprendizados relevantes continuam em `learnings/`; decisão/veredito formal
   fica registrado na seção 9 do contrato da tarefa

### Canais:
- **Issues:** Problemas e sugestões
- **Documentação:** Melhorias na docs/
- **Código:** Pull requests seguindo padrões

### Reconhecimento:
- Todos os contribuidores listados na documentação
- Aprendizados compartilhados publicamente
- Transparência total no processo

---

## 📞 SUPORTE

### Problemas Comuns:
- **Configuração:** Ver `deployment/QUICK_DEPLOY.md`
- **Desenvolvimento:** `QUICK_REFERENCE.md` e `skills/`
- **Fluxo:** `NOVA_ESTRUTURA_WORKFLOW.md`

### Recursos Adicionais:
- **Aprendizados:** `learnings/` - Lições de implementações anteriores
- **Análises:** `analysis/` - Decisões arquiteturais documentadas
- **Templates:** `templates/` - Modelos para acelerar desenvolvimento

### Contato:
- Issues no repositório oficial
- Documentação como fonte primária de verdade
- Comunidade de economia solidária

---

**Nota:** Esta documentação é atualizada continuamente com os aprendizados de cada sessão de desenvolvimento. Consulte `docs/learnings/` para as lições mais recentes.

**Licença:** Economia Solidária - Uso livre para comunidades, cooperativas e organizações de autogestão.