# PRD — MVP Plataforma de Tarifação

## 1. Visão Geral

Este documento define o MVP (**Minimum Viable Product**) de uma Plataforma de Tarifação flexível e de alta performance. O sistema será responsável por receber eventos de uso (ingress), correlacioná-los com produtos e regras de tarifação configuráveis, e calcular o valor final utilizando um motor de fórmulas dinâmicas.

A arquitetura será orientada a eventos (EDA), utilizando **Golang** para máxima concorrência e **NATS** como broker de mensageria para garantir throughput elevado e desacoplamento.

---

## 2. Arquitetura e Fluxo de Dados

O diagrama abaixo ilustra a topologia do sistema, os limites de contexto (Ingress, Engine, UI) e o fluxo de dados através do NATS.

```mermaid
graph TD
    classDef client fill:#e1f5fe,stroke:#01579b,stroke-width:2px,color:#01579b
    classDef ui fill:#f3e5f5,stroke:#4a148c,stroke-width:2px,color:#4a148c
    classDef api fill:#e8f5e9,stroke:#1b5e20,stroke-width:2px,color:#1b5e20
    classDef worker fill:#fff3e0,stroke:#e65100,stroke-width:2px,color:#e65100
    classDef nats fill:#ffebee,stroke:#b71c1c,stroke-width:2px,color:#b71c1c
    classDef engine fill:#e8eaf6,stroke:#1a237e,stroke-width:2px,color:#1a237e
    classDef db fill:#eceff1,stroke:#263238,stroke-width:2px,color:#263238
    classDef cache fill:#ffecb3,stroke:#ff8f00,stroke-width:2px,color:#ff8f00

    subgraph Atores["Atores / Sistemas Externos"]
        APIClient["Sistemas Externos (via API REST)"]:::client
        UserUI["Usuário Admin (Interface Web)"]:::client
    end

    subgraph Frontend["Frontend / UI"]
        AdminUI["Admin UI (React/Vue)"]:::ui
    end

    subgraph IngressServices["Serviços de Entrada (Ingress - Golang)"]
        EventAPI["Ingress API (POST /events)"]:::api
        BatchUpload["Batch Upload Service (File Parsing)"]:::api
        BatchWorker["Batch Workers (Processamento de Linhas)"]:::worker
    end

    subgraph Broker["Broker de Mensageria (NATS JetStream)"]
        TopicRawEvents["Tópico: events.raw"]:::nats
        TopicBilledEvents["Tópico: events.billed"]:::nats
        TopicDeadLetter["Tópico: events.dlq (Erros)"]:::nats
    end

    subgraph CoreEngine["Motor de Cálculo (Pricing Engine - Golang)"]
        Subscriber["NATS Subscriber (Goroutines)"]:::engine
        Validator["Avaliador de Elegibilidade (Match Produto/Tarifa)"]:::engine
        FormulaExecutor["Executador de Fórmulas (CEL Interpreter)"]:::engine
        ResultPublisher["NATS Publisher (Geração de Output)"]:::engine

        Subscriber --> Validator
        Validator --> FormulaExecutor
        FormulaExecutor --> ResultPublisher
    end

    subgraph Persistence["Armazenamento de Dados"]
        Postgres[("PostgreSQL (Dados Relacionais)")]:::db
        Redis[("Redis (Cache de Alta Performance)")]:::cache
    end

    ExternalBilling["Sistemas de Faturamento / Relatórios"]:::client

    UserUI -->|"Configurações & Cadastros"| AdminUI
    AdminUI -->|"CRUD (Produtos, Tarifas, Fórmulas)"| Postgres
    Postgres -.->|"Sincronização / Atualização de Cache"| Redis

    APIClient -->|"JSON Payload"| EventAPI
    EventAPI -->|"Valida Schema & Publica"| TopicRawEvents

    UserUI -->|"Upload CSV/JSON"| BatchUpload
    BatchUpload -->|"Despacha Arquivo"| BatchWorker
    BatchWorker -->|"Publica Evento Individual"| TopicRawEvents

    TopicRawEvents -->|"Consome Eventos Pendentes"| Subscriber
    Validator -.->|"Busca Metadados Produto/Tarifa"| Redis
    FormulaExecutor -.->|"Busca Lookups/Volume Tiers"| Redis
    FormulaExecutor -->|"Falha de Sintaxe/Dados"| TopicDeadLetter

    ResultPublisher -->|"Publica Evento Tarifado"| TopicBilledEvents
    TopicBilledEvents -->|"Consumidor Externo"| ExternalBilling
```

---

## 3. Requisitos Funcionais (RF)

### 3.1. Gestão de Produtos e Tarifas

- **RF-01 — Cadastro de Produtos:** Permitir a criação, edição e inativação de produtos e serviços que serão alvo de tarifação.
- **RF-02 — Definição de Estrutura de Tarifas:** Capacidade de associar múltiplas tarifas a um produto, com validade temporal (vigência inicial e final).
- **RF-03 — Tabelas de Volume e Faixas de Preço:** Suporte a cadastro de Tiers (ex: 0 a 100 transações = R$1,00; 101 a 500 = R$0,80). As faixas devem ser configuráveis por produto/cliente.
- **RF-04 — Dados de Referência (Lookups):** Permitir upload ou cadastro de tabelas auxiliares (ex: taxas de intercâmbio, impostos regionais) que as fórmulas possam consultar em tempo de cálculo.

### 3.2. Motor de Fórmulas e Cálculo (Golang)

- **RF-05 — Definição Flexível de Fórmulas:** Permitir input de expressões lógico-matemáticas (utilizando CEL — Common Expression Language) associadas a uma tarifa. Ex: `(event.amount * tier_rate) + lookup.fixed_fee`.
- **RF-06 — Resolução de Variáveis:** O motor deve ser capaz de extrair variáveis do payload do evento de entrada e combiná-las com os parâmetros e lookups do banco/cache.
- **RF-07 — Avaliação de Elegibilidade:** O motor deve identificar qual regra tarifária se aplica ao evento com base nos metadados do payload (ex: `product_id`, `merchant_id`, data do evento).

### 3.3. Ingress (Entrada de Dados)

- **RF-08 — API de Ingress (Real-time):** Endpoint REST/gRPC super leve que apenas valida o schema do evento, atribui um ID único e posta no NATS (`events.raw`).
- **RF-09 — Processamento em Lote (Batch):** Interface/API para upload de arquivos (CSV/JSONLines) de eventos passados. O backend deve quebrar o arquivo e publicar eventos individuais no NATS, limitando o rate-limit se necessário.

### 3.4. Interface do Usuário (UI)

- **RF-10 — Gestão Administrativa:** Telas limpas para CRUD das entidades estruturais (Produtos, Parâmetros, Lookups).
- **RF-11 — Editor de Regras:** Interface focada em produtividade. No MVP, deve ser um editor de texto (`monaco-editor` ou similar) com validação sintática do código CEL, evitando construtores visuais de blocos que atrasam a entrega.

---

## 4. Requisitos Não Funcionais (RNF)

| ID | Requisito | Descrição |
|----|-----------|-----------|
| RNF-01 | Arquitetura Orientada a Eventos | O NATS (preferencialmente NATS JetStream para persistência) será a espinha dorsal. Serviços não se comunicam de forma síncrona no caminho crítico. |
| RNF-02 | Linguagem e Concorrência | O backend será desenvolvido inteiramente em Golang. Goroutines serão exaustivamente utilizadas no Motor de Cálculo para processar dezenas de milhares de mensagens por segundo. |
| RNF-03 | Performance e Latência (Cache) | O Motor de Cálculo **não** deve consultar o banco relacional para cada evento. As regras, fórmulas e lookups devem ser sincronizados e lidos de um cache em memória (Redis) distribuído. |
| RNF-04 | Idempotência | O sistema deve garantir que, se um evento for reenviado pelo Ingress ou reprocessado pelo NATS, o cálculo não duplique cobranças no sistema de faturamento externo. |
| RNF-05 | Segurança de Execução (Sandbox) | Fórmulas dinâmicas devem ser processadas em um ambiente seguro. A adoção do CEL garante avaliação determinística em tempo linear e O(M) de memória, impedindo scripts maliciosos de derrubarem o worker. |
| RNF-06 | DLQ (Dead Letter Queue) | Eventos que falharem na tarifação (fórmula errada, lookup inexistente) devem ser roteados para `events.dlq` para repesca e análise posterior, sem travar a fila principal. |

---

## 5. Casos de Uso Críticos

### 5.1. Caminho Feliz — Tarifação Transacional

1. Sistema externo envia evento JSON via API de Ingress contendo `transaction_id`, `amount`, `product_code`.
2. API de Ingress posta imediatamente no NATS.
3. Subscriber Go captura o evento e faz fetch da regra do produto no Redis.
4. Identifica que o volume atual está no "Tier 2".
5. Aplica a fórmula CEL: `(amount * 0.05) + 0.50`.
6. Publica o resultado final enriquecido (valor original, taxas aplicadas, valor final) no tópico `events.billed`.

### 5.2. Caminho de Exceção — Erro de Parametrização

1. Evento entra via Batch Upload.
2. Motor tenta calcular, mas a fórmula faz referência a `lookup.taxa_fixa` que foi excluído da base de dados.
3. Interpretador CEL falha com erro de variável não resolvida.
4. Worker empacota o erro e o payload original e envia para `events.dlq`.
5. Fila principal segue processando o restante normalmente.
