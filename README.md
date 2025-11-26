# 酒店民宿智能管理系统

## 项目概述

这是一个完整的酒店民宿智能管理系统，包含房源管理、订单管理、入住退房、财务管理等核心功能。

## 技术栈

### 后端
- **语言**: Go
- **框架**: Gin + GORM
- **数据库**: MySQL (生产) / SQLite (测试)
- **缓存**: Redis
- **API**: RESTful API

### 前端
- **框架**: React + TypeScript
- **UI库**: shadcn/ui + Tailwind CSS
- **状态管理**: React Context API
- **构建工具**: Vite

### 部署
- **容器化**: Docker Compose
- **数据库**: MySQL + Redis

## 快速开始

### 1. 启动后端服务

```bash
cd backend

# 安装依赖
go mod tidy

# 启动服务
go run cmd/server/main.go
```

后端服务将运行在 `http://localhost:8080`

### 2. 启动前端服务

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端服务将运行在 `http://localhost:3000`

### 3. 使用Docker Compose启动完整环境

```bash
# 在项目根目录
docker-compose up -d
```

这将启动:
- MySQL数据库 (端口: 3306)
- Redis缓存 (端口: 6379)
- 后端API服务 (端口: 8080)
- 前端应用 (端口: 3000)

## 功能模块

### 已实现功能
- ✅ 房源管理 (Property)
- ✅ 房型管理 (RoomType)
- ✅ 房间管理 (Room)
- ✅ 完整的CRUD操作
- ✅ 前端界面 (React + shadcn/ui)
- ✅ 后端API (Go + Gin)
- ✅ 数据库设计
- ✅ 端到端测试

### 待实现功能
- 订单管理系统
- 客户管理功能
- 入住退房流程
- 财务管理模块

## API文档

### 房源管理API

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/properties` | 获取所有房源 |
| POST | `/api/properties` | 创建房源 |
| GET | `/api/properties/:id` | 获取房源详情 |
| PUT | `/api/properties/:id` | 更新房源 |
| DELETE | `/api/properties/:id` | 删除房源 |

### 房型管理API

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/room-types` | 获取所有房型 |
| POST | `/api/room-types` | 创建房型 |
| GET | `/api/room-types/:id` | 获取房型详情 |

### 房间管理API

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/rooms` | 获取所有房间 |
| POST | `/api/rooms` | 创建房间 |
| GET | `/api/rooms/:id` | 获取房间详情 |

## 测试

### 后端测试
```bash
cd backend
go test ./...
```

### 前端测试
```bash
cd frontend
npm run cypress:open  # 打开Cypress测试界面
npm run cypress:run   # 运行所有测试
```

## 项目结构

```
hotel_management_system/
├── backend/                    # Go后端服务
│   ├── cmd/server/main.go     # 应用入口
│   ├── internal/              # 核心业务逻辑
│   │   ├── handler/           # HTTP处理器
│   │   ├── service/           # 业务逻辑层
│   │   ├── repository/        # 数据访问层
│   │   ├── model/             # 数据模型
│   │   └── middleware/        # 中间件
│   └── migrations/            # 数据库迁移
├── frontend/                  # React前端应用
│   ├── src/
│   │   ├── components/        # UI组件
│   │   ├── pages/            # 页面组件
│   │   ├── services/         # API服务
│   │   └── types/            # TypeScript类型
│   └── cypress/              # 端到端测试
└── docs/                     # 项目文档
    ├── entities.md           # 实体定义
    ├── relationships.md      # 实体关系
    ├── rules.md              # 业务规则
    └── design.md             # 系统设计
```

## 开发规范

- 后端使用Go语言惯用法
- 前端使用React Hooks和TypeScript
- 所有配置通过环境变量加载
- 使用统一的API响应格式
- 错误处理和日志记录

## 许可证

MIT License