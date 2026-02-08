# Leaner - AI学习助手

Leaner是一个基于AI的学习助手项目，旨在帮助用户通过自然语言交互来获取和管理知识。它集成了大型语言模型，提供实时对话、知识检索和更新功能，为用户创造一个智能的学习环境。

## 项目特点

- 🤖 **智能对话**：集成大型语言模型，支持自然语言交互
- 📚 **知识管理**：实现知识的检索和更新功能
- 🔄 **流式响应**：支持实时流式对话，提供更好的用户体验
- 📊 **结构化日志**：详细的日志系统，便于问题排查和系统监控
- 🛠️ **模块化设计**：清晰的代码结构，易于扩展和维护
- 🗃️ **数据持久化**：使用PostgreSQL数据库存储对话和消息

## 技术栈

- **后端框架**：Go 1.20+
- **Web框架**：Gin
- **数据库**：PostgreSQL
- **ORM**：GORM
- **AI集成**：Eino框架
- **日志**：结构化日志系统
- **迁移工具**：golang-migrate

## 目录结构

```
leaner/
├── api/                # API相关文件
├── cmd/                # 命令行入口
│   └── server/         # 服务器启动文件
├── internal/           # 内部包
│   ├── analyzer/       # 消息分析器
│   ├── api/            # API处理
│   ├── models/         # 数据模型
│   ├── rag/            # RAG服务
│   ├── repositories/   # 数据存储
│   └── services/       # 业务逻辑
├── migrations/         # 数据库迁移文件
├── pkg/                # 公共包
│   ├── logger/         # 日志系统
│   ├── prompt/         # 提示词模板
│   └── utils/          # 工具函数
├── .gitignore          # Git忽略文件
├── go.mod              # Go模块文件
├── go.sum              # 依赖校验
└── README.md           # 项目说明
```

## 快速开始

### 前置条件

- Go 1.20或更高版本
- PostgreSQL数据库
- Git

### 安装步骤

1. **克隆项目**

```bash
git clone https://github.com/YH-Wang000/leaner.git
cd leaner
```

2. **安装依赖**

```bash
go mod tidy
```

3. **配置数据库**

修改数据库连接配置，确保PostgreSQL数据库可用。默认连接字符串为：

```go
postgres://postgres:123456@localhost:5432/postgres?sslmode=disable
```

4. **运行数据库迁移**

```bash
go run cmd/server/main.go
```

应用启动时会自动运行数据库迁移。

5. **启动服务器**

```bash
go run cmd/server/main.go
```

服务器默认在8080端口启动。

## API接口

### 对话管理

- **GET /api/v1/conversations** - 获取对话列表
- **POST /api/v1/conversations** - 创建新对话
- **DELETE /api/v1/conversations/{id}** - 删除对话

### 消息管理

- **GET /api/v1/conversations/{id}/messages** - 获取对话消息
- **POST /api/v1/conversations/{id}/messages** - 发送消息

## 核心功能

### 1. 智能对话

- 与AI助手进行自然语言对话
- 支持流式响应，提供实时反馈
- 上下文感知，保持对话连贯性

### 2. 知识管理

- **知识检索**：根据用户查询获取相关知识
- **知识更新**：将新的信息添加到知识库
- **持久化存储**：所有对话和知识都安全存储

### 3. 消息分析

- 定期扫描新消息
- 自动启动分析任务
- 智能处理和提取信息

## 配置

### 环境变量

- `DATABASE_URL` - 数据库连接字符串
- `PORT` - 服务器端口
- `GIN_MODE` - Gin运行模式（debug/release）

### 数据库配置

默认数据库配置：
- **主机**：localhost
- **端口**：5432
- **用户名**：postgres
- **密码**：123456
- **数据库**：postgres

## 开发指南

### 代码风格

- 遵循Go官方代码风格
- 使用`go fmt`格式化代码
- 为公共函数添加详细注释

### 测试

运行测试：

```bash
go test ./...
```

### 日志

项目使用结构化日志系统，日志文件位于`logs/`目录：
- `app.log` - 应用日志
- `analyzer.log` - 分析器日志

## 部署

### Docker部署

（预留Docker部署配置）

### 生产环境

1. 设置适当的环境变量
2. 配置数据库连接
3. 确保足够的服务器资源
4. 配置日志轮换

## 监控与维护

### 健康检查

- API端点健康状态
- 数据库连接状态
- 服务性能指标

### 常见问题

- **数据库连接失败**：检查数据库服务是否运行，连接字符串是否正确
- **API响应缓慢**：检查服务器资源，优化数据库查询
- **知识更新失败**：检查RAG服务配置和权限

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

[MIT License](LICENSE)

## 联系方式

- 项目地址：https://github.com/YH-Wang000/leaner

---

感谢使用Leaner！希望它能成为您学习和知识管理的得力助手。