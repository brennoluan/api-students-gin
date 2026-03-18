# Gin API REST

API REST para gerenciamento de estudantes construída com Go, Gin Framework e GORM ORM.

> **Curso:** [Go: validações, testes e páginas HTML](https://cursos.alura.com.br/course/go-validacoes-testes-paginas-html) — Alura

---

## 🇧🇷 Português

### Visão Geral

Este projeto é uma API REST simples para CRUD (Create, Read, Update, Delete) de registros de estudantes. Desenvolvida com Go, utiliza o framework Gin para roteamento HTTP e GORM como ORM para interação com banco de dados PostgreSQL. Inclui validações de dados, testes automatizados e páginas HTML.

Projeto desenvolvido como parte do curso **Go: validações, testes e páginas HTML** da plataforma de cursos **Alura**.

### Estrutura do Projeto

```
api-students-gin/
├── main.go              # Ponto de entrada da aplicação
├── go.mod               # Dependências do módulo Go
├── docker-compose.yml   # Configuração Docker para PostgreSQL e pgAdmin
├── controllers/
│   └── controller.go    # Handlers das requisições HTTP
├── models/
│   └── student.go       # Modelos de dados
├── routes/
│   └── routes.go        # Definição das rotas da API
├── database/
│   └── db.go            # Configuração de conexão com banco de dados
└── data/postgres/       # Volume Docker
```

### Arquitetura

O projeto segue o padrão de arquitetura em camadas:

```
Requisição HTTP → Routes → Controllers → Database
                    ↓
                  Models
```

### Dependências

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| gin-gonic/gin | v1.12.0 | Framework web |
| gorm.io/gorm | v1.31.1 | ORM |
| gorm.io/driver/postgres | v1.6.0 | Driver PostgreSQL |
| go-playground/validator/v10 | v10.30.1 | Validação de structs |

**Go Version:** 1.26.1

### Endpoints da API

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| `GET` | `/students` | Listar todos os estudantes |
| `GET` | `/student/:id` | Obter estudante por ID |
| `GET` | `/student/cpf/:cpf` | Buscar estudante por CPF |
| `GET` | `/:name` | Endpoint de saudação |
| `POST` | `/students` | Criar novo estudante |
| `PATCH` | `/student/:id` | Atualizar estudante |
| `DELETE` | `/student/:id` | Excluir estudante |

**Servidor:** `http://localhost:8000`

### Schema do Banco de Dados

**Tabela: `students`**

| Coluna | Tipo | Descrição |
|--------|------|-----------|
| `id` | serial | Chave primária |
| `created_at` | timestamp | Data de criação |
| `updated_at` | timestamp | Data de atualização |
| `deleted_at` | timestamp | Timestamp para soft delete |
| `name` | text | Nome do estudante |
| `cpf` | text | CPF do estudante |
| `rg` | text | RG do estudante |

### Como Executar

#### Pré-requisitos

- Go 1.26.1 ou superior
- Docker e Docker Compose

#### 1. Clonar o repositório

```bash
git clone https://github.com/brennoluan/api-students-gin.git
cd api-students-gin
```

#### 2. Iniciar o banco de dados com Docker

```bash
docker-compose up -d
```

Isso iniciará:
- **PostgreSQL** na porta 5432
  - Usuário: `root`
  - Senha: `root`
  - Database: `root`
- **pgAdmin** na porta 54321
  - Email: `gui@alura.com`
  - Senha: `123456`

#### 3. Instalar dependências

```bash
go mod tidy
go mod download
```

#### 4. Executar a aplicação

```bash
go run main.go
```

A API estará disponível em `http://localhost:8000`

### Exemplos de Requisições

#### Criar estudante

```bash
curl -X POST http://localhost:8000/students \
  -H "Content-Type: application/json" \
  -d '{"name": "João Silva", "cpf": "123.456.789-00", "rg": "12.345.678-9"}'
```

#### Listar todos os estudantes

```bash
curl http://localhost:8000/students
```

#### Buscar estudante por ID

```bash
curl http://localhost:8000/student/1
```

#### Buscar estudante por CPF

```bash
curl http://localhost:8000/student/cpf/123.456.789-00
```

#### Atualizar estudante

```bash
curl -X PATCH http://localhost:8000/student/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "João Silva Santos"}'
```

#### Excluir estudante

```bash
curl -X DELETE http://localhost:8000/student/1
```

### Configuração do Ambiente

As credenciais do banco de dados estão configuradas no arquivo `database/db.go`. Para produção, recomenda-se usar variáveis de ambiente.

---

## 🇺🇸 English

### Overview

This project is a simple REST API for student records CRUD (Create, Read, Update, Delete). Built with Go, it uses the Gin framework for HTTP routing and GORM as ORM for PostgreSQL database interaction. It includes data validations, automated tests, and HTML pages.

This project was developed as part of the course **Go: validações, testes e páginas HTML** from the **Alura** learning platform.

### Project Structure

```
api-students-gin/
├── main.go              # Application entry point
├── go.mod               # Go module dependencies
├── docker-compose.yml   # Docker config for PostgreSQL and pgAdmin
├── controllers/
│   └── controller.go    # HTTP request handlers
├── models/
│   └── student.go       # Data models
├── routes/
│   └── routes.go        # API route definitions
├── database/
│   └── db.go            # Database connection setup
└── data/postgres/       # Docker volume
```

### Architecture

The project follows a layered architecture pattern:

```
HTTP Request → Routes → Controllers → Database
                    ↓
                  Models
```

### Dependencies

| Package | Version | Description |
|---------|---------|-------------|
| gin-gonic/gin | v1.26.1 | Web framework |
| gorm.io/gorm | v1.31.1 | ORM library |
| gorm.io/driver/postgres | v1.6.0 | PostgreSQL driver |
| go-playground/validator/v10 | v10.30.1 | Struct validation |

**Go Version:** 1.26.1

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/students` | List all students |
| `GET` | `/student/:id` | Get student by ID |
| `GET` | `/student/cpf/:cpf` | Search student by CPF |
| `GET` | `/:name` | Greeting endpoint |
| `POST` | `/students` | Create new student |
| `PATCH` | `/student/:id` | Update student |
| `DELETE` | `/student/:id` | Delete student |

**Server:** `http://localhost:8000`

### Database Schema

**Table: `students`**

| Column | Type | Description |
|--------|------|-------------|
| `id` | serial | Primary key |
| `created_at` | timestamp | Creation timestamp |
| `updated_at` | timestamp | Last update timestamp |
| `deleted_at` | timestamp | Soft delete timestamp |
| `name` | text | Student name |
| `cpf` | text | Brazilian individual taxpayer registry |
| `rg` | text | Brazilian identity document number |

### Getting Started

#### Prerequisites

- Go 1.26.1 or higher
- Docker and Docker Compose

#### 1. Clone the repository

```bash
git clone https://github.com/brennoluan/api-students-gin.git
cd api-students-gin
```

#### 2. Start the database with Docker

```bash
docker-compose up -d
```

This will start:
- **PostgreSQL** on port 5432
  - User: `root`
  - Password: `root`
  - Database: `root`
- **pgAdmin** on port 54321
  - Email: `gui@alura.com`
  - Password: `123456`

#### 3. Install dependencies

```bash
go mod tidy
go mod download
```

#### 4. Run the application

```bash
go run main.go
```

The API will be available at `http://localhost:8000`

### Request Examples

#### Create student

```bash
curl -X POST http://localhost:8000/students \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "cpf": "123.456.789-00", "rg": "12.345.678-9"}'
```

#### List all students

```bash
curl http://localhost:8000/students
```

#### Get student by ID

```bash
curl http://localhost:8000/student/1
```

#### Get student by CPF

```bash
curl http://localhost:8000/student/cpf/123.456.789-00
```

#### Update student

```bash
curl -X PATCH http://localhost:8000/student/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe Smith"}'
```

#### Delete student

```bash
curl -X DELETE http://localhost:8000/student/1
```

### Environment Configuration

Database credentials are configured in `database/db.go`. For production, it's recommended to use environment variables.

---

## License

This project is open source and available under the MIT License.
