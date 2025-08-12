# Log Ingestor – Backend (Go + BoltDB)

## Visão Geral
Coleta e persiste logs JSON em BoltDB, com endpoint de listagem.

## Funcionalidades
- Ingestão via POST
- Armazenamento por timestamp
- Listagem em JSON

## Tecnologias Utilizadas
- net/http
- go.etcd.io/bbolt

## Pré-requisitos
- Go 1.22+

## Como Executar
Clone o repositório:
```bash
git clone https://github.com/seu-usuario/log-ingestor-boltdb.git
cd log-ingestor-boltdb
```

Instale dependências e rode em dev:
```bash
go mod tidy
go run ./...
```

Acesse no navegador/cliente:
```text
POST http://localhost:8082/ingest | GET http://localhost:8082/logs
```

## Scripts Disponíveis
- `go run ./...` – executa em modo de desenvolvimento
- `go build` – gera binário de produção
- `go test ./...` – executa testes (se houver)

## Estrutura do Projeto
```
main.go
go.mod
logs.db (gerado em runtime)
```

## Habilidades Demonstradas
Persistência key-value, ingestão de dados, endpoints REST simples.
