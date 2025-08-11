# Go User GraphQL REST API

Ứng dụng Go cung cấp cả REST API và GraphQL API để quản lý người dùng, được xây dựng theo Clean Architecture pattern.

## 🏗️ Kiến trúc hệ thống (Clean Architecture)

```
cmd/server/                     # Entry point - khởi tạo ứng dụng
├── main.go                     # Main function, setup dependencies

internal/
├── domain/                     # Domain Layer - Business entities
│   └── user.go                 # User entity với GORM tags
│
├── usecase/                    # Use Case Layer - Business logic
│   └── user_service.go         # UserService interface & implementation
│
├── infrastructure/             # Infrastructure Layer - External concerns
│   ├── config/                 # Configuration management
│   └── persistence/            # Database access
│       ├── postgres.go         # Database connection setup
│       └── user_repository.go  # UserRepository implementation với GORM
│
└── interfaces/                 # Interface Layer - External interfaces
    └── api/                    # HTTP API
        ├── handlers/           # REST API handlers
        └── routes/             # Route configurations

graph/                          # GraphQL Layer
├── schema.graphqls            # GraphQL schema definition
├── resolver.go                # GraphQL resolvers implementation
├── generated.go               # Auto-generated GraphQL code
└── models_gen.go              # Auto-generated GraphQL models
```

## 🚀 Tính năng chính

### REST API Endpoints
- **CRUD operations** cho User entity
- **Cursor-based pagination** cho performance tốt với large datasets
- **JSON API** responses với proper HTTP status codes
- **Validation** tại presentation layer

### GraphQL API
- **Queries**: Lấy thông tin user và danh sách users
- **Mutations**: Tạo, cập nhật, xóa users
- **GraphQL Playground** để test API interactively
- **Type-safe schema** với GQLGEN
- **Cursor-based pagination** tương tự REST API

### Database
- **PostgreSQL** với GORM ORM
- **Auto-migrations** cho User table
- **Timestamps** tự động (CreatedAt, UpdatedAt)
- **Transaction support** through GORM

## 🛠️ Công nghệ sử dụng

- **Go 1.21+** - Programming language
- **Gin** - HTTP web framework cho REST API
- **GQLGEN** - GraphQL server generator và framework
- **GORM** - ORM cho database operations
- **PostgreSQL** - Primary database
- **Zap** - Structured logging
- **Viper** - Configuration management

## 📦 Cài đặt và chạy

### 1. Clone repository
```bash
git clone <repository-url>
cd go_user_graphql_rest
```

### 2. Cài đặt dependencies
```bash
go mod tidy
```

### 3. Cấu hình database
Tạo file `config.yml`:
```yaml
server:
  port: "8090"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "your_password"
  dbname: "user_management"
  sslmode: "disable"
```

### 4. Chạy ứng dụng
```bash
go run cmd/server/main.go
```

Server sẽ chạy trên `http://localhost:8090`

## 📚 API Documentation

### REST API Endpoints

#### Base URL: `http://localhost:8090/api`

---

#### 1. Lấy danh sách users (với pagination)
```bash
GET /api/users?cursor=0&limit=20
```

**Response:**
```json
{
  "data": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "createdAt": "2024-01-01T00:00:00Z",
      "updatedAt": "2024-01-01T00:00:00Z"
    }
  ],
  "nextCursor": 1,
  "hasMore": true
}
```

**Curl Example:**
```bash
curl --location 'http://localhost:8090/api/users?cursor=0&limit=5'
```

---

#### 2. Lấy thông tin user theo ID
```bash
GET /api/users/:id
```

**Response:**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "createdAt": "2024-01-01T00:00:00Z",
  "updatedAt": "2024-01-01T00:00:00Z"
}
```

**Curl Example:**
```bash
curl --location 'http://localhost:8090/api/users/1'
```

---

#### 3. Tạo user mới
```bash
POST /api/users
```

**Request Body:**
```json
{
  "name": "Jane Smith",
  "email": "jane@example.com"
}
```

**Response:** `201 Created`
```json
{
  "id": 2,
  "name": "Jane Smith",
  "email": "jane@example.com",
  "createdAt": "2024-01-01T10:00:00Z",
  "updatedAt": "2024-01-01T10:00:00Z"
}
```

**Curl Example:**
```bash
curl --location 'http://localhost:8090/api/users' \
--header 'Content-Type: application/json' \
--data '{
    "name": "Jane Smith",
    "email": "jane@example.com"
}'
```

---

#### 4. Cập nhật user
```bash
PUT /api/users/:id
```

**Request Body:** (Partial update supported)
```json
{
  "name": "Jane Doe",
  "email": "jane.doe@example.com"
}
```

**Response:** `200 OK`
```json
{
  "id": 2,
  "name": "Jane Doe",
  "email": "jane.doe@example.com",
  "createdAt": "2024-01-01T10:00:00Z",
  "updatedAt": "2024-01-01T11:00:00Z"
}
```

**Curl Example:**
```bash
curl --location --request PUT 'http://localhost:8090/api/users/2' \
--header 'Content-Type: application/json' \
--data '{
    "name": "Jane Doe Updated"
}'
```

---

#### 5. Xóa user
```bash
DELETE /api/users/:id
```

**Response:** `204 No Content`

**Curl Example:**
```bash
curl --location --request DELETE 'http://localhost:8090/api/users/2'
```

---

### GraphQL API

#### Endpoint: `http://localhost:8090/graphql`
#### Playground: `http://localhost:8090/playground`

---

#### GraphQL Schema
```graphql
type User {
  id: ID!
  name: String!
  email: String!
  createdAt: String
  updatedAt: String
}

type SearchUsersResult {
  data: [User]
  nextCursor: ID
  hasMore: Boolean
}

type Query {
  # Test connection
  hello: String
  
  # Lấy user theo ID
  user(id: ID!): User
  
  # Lấy danh sách users với pagination
  users(cursor: ID, limit: Int): SearchUsersResult
  
  # Tìm kiếm users (TODO: chưa implement)
  searchUsers(email: String, name: String, cursor: ID, limit: Int): SearchUsersResult
}

type Mutation {
  # Tạo user mới
  createUser(name: String!, email: String!): User
  
  # Cập nhật user
  updateUser(id: ID!, name: String, email: String): User
  
  # Xóa user
  deleteUser(id: ID!): User
}
```

---

#### GraphQL Queries Examples

##### 1. Test connection
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "{ hello }"
}'
```

---

##### 2. Lấy user theo ID
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "{ user(id: \"1\") { id name email createdAt updatedAt } }"
}'
```

---

##### 3. Lấy danh sách users với pagination
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "{ users { data { id name email } nextCursor hasMore } }"
}'
```

**Với cursor và limit:**
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "query($cursor: ID, $limit: Int) { users(cursor: $cursor, limit: $limit) { data { id name email } nextCursor hasMore } }",
    "variables": { "cursor": "5", "limit": 3 }
}'
```

---

##### 4. Multiple queries trong một request
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "{ allUsers: users { data { id } } firstUser: user(id: \"1\") { name email } }"
}'
```

---

#### GraphQL Mutations Examples

##### 1. Tạo user mới
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "mutation { createUser(name: \"Alice Johnson\", email: \"alice@example.com\") { id name email createdAt } }"
}'
```

**Với variables:**
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "mutation($name: String!, $email: String!) { createUser(name: $name, email: $email) { id name email createdAt } }",
    "variables": { "name": "Bob Wilson", "email": "bob@example.com" }
}'
```

---

##### 2. Cập nhật user
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "mutation { updateUser(id: \"1\", name: \"John Doe Updated\") { id name email updatedAt } }"
}'
```

---

##### 3. Xóa user
```bash
curl --location 'http://localhost:8090/graphql' \
--header 'Content-Type: application/json' \
--data '{
    "query": "mutation { deleteUser(id: \"1\") { id name email } }"
}'
```

---

## 🗄️ Database Schema

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_created_at ON users(created_at);
```

## 🔧 Development

### GraphQL Code Generation với GQLGEN

Dự án này sử dụng **GQLGEN v0.17.78** để auto-generate GraphQL server code từ schema.

#### Cài đặt GQLGEN
```bash
# Cài đặt GQLGEN CLI tool
go install github.com/99designs/gqlgen@v0.17.78
```

#### Cấu hình GQLGEN

File `gqlgen.yml` cấu hình code generation:
```yaml
# Where are all the schema files located? globs are supported eg  src/**/*.graphqls
schema:
  - graph/*.graphqls

# Where should the generated server code go?
exec:
  filename: graph/generated.go
  package: graph

# Uncomment to enable federation
# federation:
#   filename: graph/federation.go
#   package: graph

# Where should any generated models go?
model:
  filename: graph/models_gen.go
  package: graph

# Where should the resolver implementations go?
resolver:
  layout: follow-schema
  dir: graph
  package: graph
  filename_template: "{name}.resolvers.go"

# Optional: turn on use ` + "`" + `gqlgen:"fieldName"` + "`" + ` tags in your models
# struct_tag: json

# Optional: turn on to use []Thing instead of []*Thing
# omit_slice_element_pointers: false

# Optional: turn on to skip generation of ComplexityRoot struct content and Complexity function
# omit_complexity: false

# Optional: turn on to not generate directives to generated code
# omit_gqlgen_file_notice: false

# Optional: turn on to exclude the gqlgen version in the generated file notice
# omit_gqlgen_version_in_file_notice: false

# Optional: turn off to make struct-type struct fields not use pointers
# e.g. type Thing struct { FieldA OtherThing } instead of { FieldA *OtherThing }
# struct_fields_always_pointers: true

# Optional: turn off to make resolvers return values instead of pointers for structs
# resolvers_always_return_pointers: true

# Optional: turn on to use panic instead of log when validator is nil
# omit_validator_log: false

# Optional: set to speed up generation time by not performing a final validation pass.
# skip_validation: true

# Optional: pass any directives you want to remain in the generated schema here
# directive_root:
#   directive_name: github.com/package/with/directive

# Optional: build the federated schema
# federated: true

# gqlgen will search for any type names in the schema in these go packages
# if they match it will use them, otherwise it will generate them.
# autobind:
#  - "github.com/99designs/gqlgen/example/dataloader"

# This section declares type mapping between the GraphQL and go type systems
#
# The first line in each type will be used as defaults for resolver arguments and
# modelgen, the others will be allowed when binding to fields. Configure them to
# your liking
models:
  ID:
    model:
      - github.com/99designs/gqlgen/graphql.ID
      - github.com/99designs/gqlgen/graphql.Int
      - github.com/99designs/gqlgen/graphql.Int64
      - github.com/99designs/gqlgen/graphql.Int32
  Int:
    model:
      - github.com/99designs/gqlgen/graphql.Int
      - github.com/99designs/gqlgen/graphql.Int64
      - github.com/99designs/gqlgen/graphql.Int32
```

#### Workflow Generation Process

##### 1. Định nghĩa GraphQL Schema
Chỉnh sửa file `graph/schema.graphqls` để định nghĩa types, queries, mutations:

```graphql
type User {
  id: ID!
  name: String!
  email: String!
  createdAt: String
  updatedAt: String
}

type Query {
  user(id: ID!): User
  users(cursor: ID, limit: Int): SearchUsersResult
}

type Mutation {
  createUser(name: String!, email: String!): User
}
```

##### 2. Generate Code
Chạy command để generate code từ schema:
```bash
# Từ root directory của project
go run github.com/99designs/gqlgen generate

# Hoặc nếu đã install global
gqlgen generate

# Hoặc sử dụng go generate (với //go:generate directive trong resolver.go)
go generate ./graph
```

##### 3. Files được generate
```
graph/
├── generated.go         # Server implementation, không edit
├── models_gen.go        # GraphQL models, không edit  
├── resolver.go          # Resolver implementations - EDIT HERE (có //go:generate directive)
└── schema.graphqls      # GraphQL schema definition - EDIT HERE
```

**Lưu ý quan trọng**: File `resolver.go` phải có directive `//go:generate` ở dòng đầu:
```go
//go:generate go run github.com/99designs/gqlgen generate

package graph
// ... rest of code
```

##### 4. Implement Resolvers
Sau khi generate, implement các resolver methods trong `graph/resolver.go`:

```go
// CreateUser - Implement resolver cho createUser mutation
func (r *mutationResolver) CreateUser(ctx context.Context, name string, email string) (*domain.User, error) {
    // Implementation here
    user := &domain.User{
        Name:  name,
        Email: email,
    }
    return r.UserService.CreateUser(user)
}
```

#### Development Workflow

##### Thêm field mới vào User type:
```bash
# 1. Cập nhật schema trong graph/schema.graphqls
# Ví dụ thêm field phone:
type User {
  id: ID!
  name: String!
  email: String!
  phone: String          # <- Field mới
  createdAt: String
  updatedAt: String
}

# 2. Cập nhật domain model trong internal/domain/user.go
type User struct {
  ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
  Name      string    `json:"name"`
  Email     string    `json:"email"`
  Phone     string    `json:"phone"`     # <- Field mới
  CreatedAt time.Time `json:"createdAt"`
  UpdatedAt time.Time `json:"updatedAt"`
}

# 3. Regenerate GraphQL code
go generate ./graph

# 4. Update database migration nếu cần
# 5. Implement resolver nếu cần (cho computed fields)
```

##### Thêm query/mutation mới:
```bash
# 1. Thêm vào schema
echo 'type Query {
  user(id: ID!): User
  searchUsersByEmail(email: String!): [User]  # <- Query mới
}' >> graph/schema.graphqls

# 2. Generate code
gqlgen generate

# 3. Implement resolver trong resolver.go
```

#### Custom Scalars và Models

##### Map GraphQL types tới Go types trong gqlgen.yml:
```yaml
models:
  User:
    model: go_user_graphql_rest/internal/domain.User  # Map tới domain model
  DateTime:
    model: time.Time  # Custom scalar cho timestamps
  
autobind:
  - go_user_graphql_rest/internal/domain  # Auto-bind domain models
```

#### Debugging Generation

##### Kiểm tra config:
```bash
gqlgen version  # Check GQLGEN version
gqlgen config   # Validate gqlgen.yml config
```

##### Common issues:
- **Import cycles**: Tách domain models ra khỏi graph package
- **Type conflicts**: Sử dụng autobind hoặc explicit mapping
- **Schema validation**: Kiểm tra GraphQL syntax trong .graphqls

#### Tools Integration

##### VS Code Extensions:
- **GraphQL**: Syntax highlighting cho .graphqls files
- **Go**: IntelliSense cho generated code

##### Git Hooks:
```bash
# Pre-commit hook để ensure generated code is up-to-date
#!/bin/sh
gqlgen generate
git add graph/generated.go graph/models_gen.go
```

### Quick Development Commands

```bash
# Generate GraphQL code (sử dụng go:generate directive)
go generate ./graph

# Hoặc generate trực tiếp
go run github.com/99designs/gqlgen generate

# Run tests
go test ./...

# Build binary
go build -o bin/server cmd/server/main.go

# Run server
go run cmd/server/main.go
```

## 📝 Code Structure Explanation

### 1. Domain Layer (`internal/domain/`)
- **Mục đích**: Chứa business entities và domain rules
- **Đặc điểm**: Không phụ thuộc vào external layers
- **Ví dụ**: `User` struct với business rules và validation

### 2. Use Case Layer (`internal/usecase/`)
- **Mục đích**: Chứa application business logic
- **Đặc điểm**: Orchestrate data flow giữa domain và infrastructure
- **Ví dụ**: `UserService` xử lý CRUD operations với business validation

### 3. Infrastructure Layer (`internal/infrastructure/`)
- **Mục đích**: Xử lý external concerns (database, config, etc.)
- **Đặc điểm**: Implementation details cho interfaces từ use case layer
- **Ví dụ**: `UserRepository` implement database operations với GORM

### 4. Interface Layer (`internal/interfaces/`)
- **Mục đích**: External interfaces (HTTP, GraphQL, CLI, etc.)
- **Đặc điểm**: Translate external requests thành use case calls
- **Ví dụ**: REST handlers và GraphQL resolvers

### 5. Dependency Flow
```
Interface Layer → Use Case Layer → Infrastructure Layer
     ↓                ↓                    ↓
REST/GraphQL → UserService → UserRepository → Database
```

## 🚀 Performance Features

### Cursor-based Pagination
- **Ưu điểm**: Consistent performance với large datasets
- **Cách hoạt động**: Sử dụng ID làm cursor thay vì offset
- **Implementation**: `WHERE id > cursor ORDER BY id LIMIT n+1`

### Database Optimizations
- **Indexes**: Trên email và created_at cho fast lookups
- **GORM**: Efficient ORM với connection pooling
- **Transactions**: Automatic transaction support

### Caching Strategies (Future)
- **Redis**: Cache frequently accessed users
- **Application level**: In-memory cache cho metadata
- **CDN**: Cache static GraphQL schema

## 🔐 Security Considerations

### Input Validation
- **REST**: JSON schema validation tại handler layer
- **GraphQL**: Type-safe validation với GQLGEN
- **Database**: GORM protection against SQL injection

### Authentication & Authorization (Future)
- **JWT**: Token-based authentication
- **RBAC**: Role-based access control
- **GraphQL**: Field-level authorization

## 🐛 Error Handling

### REST API
- **400 Bad Request**: Invalid input hoặc malformed JSON
- **404 Not Found**: Resource không tồn tại
- **500 Internal Server Error**: Server-side errors

### GraphQL API
- **GraphQL Errors**: Structured error responses
- **Field Errors**: Per-field error handling
- **Null Handling**: Graceful null value handling

## 📊 Monitoring & Logging

### Structured Logging
- **Zap**: High-performance structured logger
- **Levels**: Debug, Info, Warn, Error
- **Context**: Request ID tracking across layers

### Metrics (Future)
- **Prometheus**: Application metrics
- **Grafana**: Monitoring dashboards
- **Health Checks**: Readiness và liveness probes

## 🧪 Testing Strategy

### Unit Tests
- **Domain**: Business logic testing
- **Use Cases**: Service layer testing với mocks
- **Repositories**: Database interaction testing

### Integration Tests
- **API**: End-to-end REST và GraphQL testing
- **Database**: Real database testing với test containers

### Performance Tests
- **Load Testing**: Concurrent user simulation
- **Benchmarks**: Critical path performance measurement

## 🚀 Deployment

### Docker
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
CMD ["./server"]
```

### Kubernetes
- **ConfigMap**: Configuration management
- **Secrets**: Database credentials
- **Services**: Load balancing
- **Ingress**: External access

## 🤝 Contributing

1. Fork repository
2. Create feature branch
3. Implement changes với tests
4. Ensure all tests pass
5. Submit pull request

## 📄 License

MIT License - xem file LICENSE để biết thêm chi tiết.

---

**Developed with ❤️ using Go, GraphQL, và Clean Architecture principles**