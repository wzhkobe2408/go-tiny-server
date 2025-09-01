# Go Tiny Server

一个使用 Go 语言构建的简单 Todo List REST API 服务器。

## 特性

- 基于 GORM ORM 的数据库操作（已从原始 SQL 查询迁移）
- MySQL 数据库支持
- RESTful API 设计
- 完整的 CRUD 操作
- 自动数据库迁移
- 健康检查端点
- CORS 支持
- Docker 部署支持

## 技术栈

- **语言**: Go 1.21+
- **Web 框架**: Gorilla Mux
- **ORM**: GORM v1.30.2
- **数据库**: MySQL 8.0+
- **数据库驱动**: GORM MySQL Driver
- **容器化**: Docker & Docker Compose

## 数据库架构

使用 GORM 自动迁移功能，表结构会自动创建和管理：

```go
type Todo struct {
    ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
    Title       string    `json:"title" gorm:"size:255;not null"`
    Description string    `json:"description" gorm:"type:text"`
    Completed   bool      `json:"completed" gorm:"default:false"`
    CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
```

## API 端点

- `GET /health` - 健康检查
- `POST /todos` - 创建新的 todo
- `GET /todos` - 获取所有 todos
- `GET /todos/{id}` - 获取特定 todo
- `PUT /todos/{id}` - 更新 todo
- `DELETE /todos/{id}` - 删除 todo

## 快速开始

### 使用 Docker Compose

1. 克隆仓库
2. 运行 `docker-compose up -d`
3. 服务器将在 `http://localhost:8080` 启动

### 手动运行

1. 确保 MySQL 运行并创建数据库
2. 设置环境变量或使用默认配置
3. 运行 `go run main.go`

## 环境变量

- `DB_HOST` - 数据库主机 (默认: localhost)
- `DB_PORT` - 数据库端口 (默认: 3306)
- `DB_USER` - 数据库用户名 (默认: root)
- `DB_PASSWORD` - 数据库密码 (默认: password)
- `DB_NAME` - 数据库名称 (默认: todo_db)

## 项目结构

```
.
├── config/          # 数据库配置
├── handler/         # HTTP处理器
├── model/           # 数据模型和仓库（使用GORM）
├── service/         # 业务逻辑层
├── main.go          # 主程序入口
├── docker-compose.yml
└── Dockerfile
```

## 从原始 SQL 迁移到 GORM

本项目已成功从原始 SQL 查询迁移到 GORM ORM，主要改进包括：

- **自动表管理**: 使用 GORM 的 AutoMigrate 功能
- **类型安全**: 强类型的模型定义
- **查询简化**: 使用 GORM 的链式查询 API
- **自动时间戳**: 自动处理 created_at 和 updated_at 字段
- **更好的错误处理**: 统一的错误类型和状态码

## 测试

运行测试：

```bash
go test ./...
```

## 许可证

MIT
