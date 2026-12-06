# Go Event Sourcing & CQRS Todo Application

Uma aplicação completa em Go demonstrando **Event Sourcing** e **CQRS (Command Query Responsibility Segregation)** de forma totalmente desacoplada para um CRUD de Tarefas (To-Do).

---

## 🏛️ Arquitetura e Padrões

```
                      ┌────────────────────────────────────────────────────────┐
                      │                       WRITE SIDE                       │
                      └────────────────────────────────────────────────────────┘
                                                 │
[HTTP Request] ──> [TaskHandler] ──> [CommandBus (Mediator)]
                                                 │
                                                 ▼
                                     [TaskCommandHandler]
                                                 │
                               ┌─────────────────┴─────────────────┐
                               ▼                                   ▼
                   [Load Stream (History)]               [Execute Business Logic]
                               │                                   │
                               ▼                                   ▼
                      [Rehydrate Aggregate] ────────────> [Task Aggregate Root]
                                                                   │
                                                            (Generates Events)
                                                                   │
                                                                   ▼
                                                       [Save to Event Store]
                                                      (Optimistic Lock Check)
                                                                   │
                      ┌────────────────────────────────────────────┴───────────┐
                      │                       READ SIDE                        │
                      └────────────────────────────────────────────────────────┘
                                                 │
                                                 ▼
                                       [Async Event Bus]
                                       (Worker Go-Routines)
                                                 │
                                                 ▼
                                     [TaskProjectionHandler]
                                                 │
                                                 ▼
                                    [SQLite Read Model Table]
                                                 ▲
                                                 │
[HTTP GET] ───────> [TaskHandler] ───────────────┘
```

### 1. Camada de Domínio (`internal/domain/task`)
- **Agregado (`Task`)**: Único ponto de mutação do estado. Contém as regras de negócio puras (ex: não permite atualizar tarefas concluídas ou excluídas, não permite concluir tarefa já concluída).
- **Eventos (`Events`)**: Fatos imutáveis que já aconteceram no passado (`TaskCreatedEvent`, `TaskDescriptionUpdatedEvent`, `TaskCompletedEvent`, `TaskDeletedEvent`).
- **Comandos (`Commands`)**: Intenções de alterar o estado (`CreateTaskCommand`, `UpdateTaskDescriptionCommand`, `CompleteTaskCommand`, `DeleteTaskCommand`).

### 2. Barramento de Comandos (`internal/infra/commandbus`)
- Padrão **Mediator in-memory** que desacopla os controladores HTTP da execução das regras de negócio. O controlador despacha o comando sem saber quem ou como ele será processado.

### 3. Event Store com Concorrência Otimista (`internal/infra/eventstore`)
- Os eventos são a única fonte da verdade e são gravados na tabela `events` com chave primária composta `(aggregate_id, version)`.
- Antes de gravar novos eventos, verifica atomicamente se a versão atual bate com a `expectedVersion`, prevenindo *race conditions*.

### 4. Barramento de Eventos e Projeções CQRS (`internal/infra/eventbus` & `internal/infra/projection`)
- **Event Bus Assíncrono**: Despacha eventos através de *Go channels* para múltiplos workers em background.
- **Projeção de Leitura**: Atualiza a tabela `task_projections` de forma idempotente (`WHERE version < ?`), garantindo consultas de leitura ultrarrápidas sem sobrecarregar o stream de eventos.

### 5. Camada de Transporte (`internal/transport/http`)
- Construído com `net/http` moderno do Go 1.22+, aproveitando roteamento nativo por método e parâmetros de rota (`POST /tasks`, `GET /tasks/{id}`, etc.).

---

## 📁 Estrutura de Diretórios

```text
go-event-sourcing-todo/
├── cmd/
│   └── api/
│       └── main.go                 # Inicialização, injeção de dependências e graceful shutdown
├── internal/
│   ├── domain/                     # Camada pura de domínio (regras de negócio)
│   │   ├── command.go              # Interface Command
│   │   ├── event.go                # Interface e struct base Event
│   │   └── task/
│   │       ├── aggregate.go        # Agregado Task com regras de negócio e Apply
│   │       ├── aggregate_test.go   # Testes unitários do agregado e reidratação
│   │       ├── commands.go         # Definições de comandos de Task
│   │       ├── events.go           # Definições de eventos de Task
│   │       └── repository.go       # Interface do repositório de domínio
│   ├── infra/
│   │   ├── commandbus/             # Barramento de comandos Mediator
│   │   │   ├── bus.go
│   │   │   ├── bus_test.go
│   │   │   └── task_handlers.go    # Handlers dos comandos de Task
│   │   ├── eventbus/               # Barramento assíncrono de eventos via canais
│   │   │   ├── bus.go
│   │   │   └── bus_test.go
│   │   ├── eventstore/             # SQLite Event Store com Optimistic Locking
│   │   │   ├── store.go
│   │   │   └── task_repository.go  # Implementação do task.Repository
│   │   └── projection/             # Read Model CQRS
│   │       ├── handler.go          # Event handler que projeta na tabela de leitura
│   │       ├── read_model.go       # DTO / Struct de leitura
│   │       └── repository.go       # Repositório SQLite da projeção
│   ├── pkg/
│   │   └── uuid/                   # Gerador RFC 4122 v4 UUID puro em Go
│   └── transport/
│       └── http/                   # Endpoints REST com net/http nativo
│           ├── handler.go
│           └── router.go
├── data/                           # Diretório onde o arquivo SQLite (tasks.db) é criado
├── go.mod
└── README.md
```

---

## 🚀 Como Executar

### Pré-requisito: Instalar o Go (se ainda não tiver)

No Ubuntu/Debian:
```bash
sudo apt update
sudo apt install -y golang-go
```

Ou instale a versão oficial mais recente:
```bash
# Baixar e extrair para /usr/local/go
curl -OL https://go.dev/dl/go1.22.6.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.22.6.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### 1. Baixar dependências
```bash
cd /home/gvao/.gemini/antigravity/scratch/go-event-sourcing-todo
go mod tidy
```

### 2. Rodar os testes unitários
```bash
go test ./... -v
```

### 3. Iniciar o servidor HTTP
```bash
go run ./cmd/api
```
Por padrão o servidor iniciará na porta `8080` e criará o banco SQLite em `data/tasks.db`.

---

## 📡 Exemplos de Uso com cURL

### 1. Criar uma nova Tarefa (POST /tasks)
```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Aprender Event Sourcing",
    "description": "Compreender Agregados, Event Store e CQRS"
  }'
```
*Resposta (`201 Created`):*
```json
{
  "id": "e4b52ff6-b183-42e7-9169-caad8901b0f5",
  "message": "task creation command accepted"
}
```

### 2. Listar todas as Tarefas (GET /tasks - Read Model)
```bash
curl -i http://localhost:8080/tasks
```
*Resposta (`200 OK`):*
```json
[
  {
    "id": "e4b52ff6-b183-42e7-9169-caad8901b0f5",
    "title": "Aprender Event Sourcing",
    "description": "Compreender Agregados, Event Store e CQRS",
    "status": "PENDING",
    "version": 1,
    "created_at": "2026-11-14T23:30:00Z",
    "updated_at": "2026-11-14T23:30:00Z"
  }
]
```

### 3. Consultar Tarefa por ID (GET /tasks/{id})
```bash
curl -i http://localhost:8080/tasks/e4b52ff6-b183-42e7-9169-caad8901b0f5
```

### 4. Atualizar Descrição da Tarefa (PUT /tasks/{id})
```bash
curl -i -X PUT http://localhost:8080/tasks/e4b52ff6-b183-42e7-9169-caad8901b0f5 \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Compreender Agregados, Event Store, Projeções e Concorrência Otimista"
  }'
```

### 5. Concluir a Tarefa (PATCH /tasks/{id}/complete)
```bash
curl -i -X PATCH http://localhost:8080/tasks/e4b52ff6-b183-42e7-9169-caad8901b0f5/complete
```

### 6. Excluir a Tarefa (DELETE /tasks/{id})
```bash
curl -i -X DELETE http://localhost:8080/tasks/e4b52ff6-b183-42e7-9169-caad8901b0f5
```
