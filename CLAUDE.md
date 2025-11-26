# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是一个酒店民宿智能管理系统，基于需求文档 (`docs/request_desc.md`) 设计，包含房源管理、订单管理、入住退房、财务管理等核心功能。

## 技术架构

### 后端架构
- **语言**: Go (首选) 或 Python/Flask (备选)
- **数据库**: MySQL (生产环境), SQLite 内存数据库 (测试环境)
- **缓存**: Redis
- **API 设计**: RESTful API
- **认证**: JWT

### 前端架构
- **框架**: React + TypeScript
- **UI 库**: shadcn/ui + Tailwind CSS
- **状态管理**: React Context API (中小型应用) / Redux Toolkit (大型应用)
- **构建工具**: Vite

## 项目结构

### 后端目录结构 (Go)
```
backend/
├── cmd/server/           # 应用入口点
├── internal/
│   ├── handler/          # HTTP 请求处理器
│   ├── service/          # 业务逻辑层
│   ├── repository/       # 数据访问层
│   ├── model/            # 数据模型
│   └── middleware/       # 中间件
├── pkg/                  # 公共库
├── migrations/           # 数据库迁移
└── configs/              # 配置文件
```

### 前端目录结构
```
frontend/
├── src/
│   ├── components/       # 可复用组件
│   ├── pages/           # 页面组件
│   ├── services/        # API 服务
│   ├── store/           # 状态管理
│   └── types/           # TypeScript 类型定义
└── public/              # 静态资源
```

## 核心实体与关系

### 主要业务实体
- **Property (房源)**: 管理民宿或酒店分店
- **RoomType (房型)**: 定义房间规格和基础配置
- **Room (房间)**: 具体的房间实例
- **Order (订单)**: 客户预订记录
- **Customer (客户)**: 客户信息管理
- **CheckIn/CheckOut (入住/退房)**: 入住流程管理
- **Payment (支付)**: 支付交易记录

### 关键关系
- Property 1:N RoomType 1:N Room
- Customer 1:N Order 1:N OrderItem N:1 Room
- Order 1:1 CheckIn 1:1 CheckOut
- Order 1:N Payment 1:1 Bill

## 业务规则要点

### 订单管理
- 订单状态流转: `pending` → `confirmed` → `paid` → `checked_in` → `checked_out`
- 房间可用性检查: 确保预订时间段内房间未被占用
- 价格计算: 基于房型基础价格和动态价格规则

### 入住管理
- 入住时间: 14:00 后入住，12:00 前退房
- 身份证验证: 入住时必须验证客户身份证
- 电子钥匙: 支持生成门锁密码

### 权限控制
- 基于角色的访问控制 (RBAC)
- 用户数据访问范围限制 (按房源划分)

## 开发规范

### 后端开发 (Go)
- 严格遵循 Go 语言惯用法
- 错误处理: 使用守卫子句和尽早返回模式
- 函数设计: 推荐 RORO (Receive an Object, Return an Object) 模式
- 日志: 使用 log/slog 进行结构化日志记录

### 前端开发 (React)
- 全面使用 Functional Components 和 React Hooks
- 类型安全: 所有代码使用 TypeScript
- UI 实现: 优先使用 shadcn/ui 组件

### 数据库设计
- 所有表包含 `id` (UUID)、`created_time`、`updated_time`
- 重要业务数据采用软删除
- 合理使用索引优化查询性能

## 测试策略

### 数据库测试
- 使用 SQLite 内存数据库进行单元测试和集成测试
- 连接字符串: `file::memory:?cache=shared`
- 测试数据自动创建和清理

### API 测试
- 测试所有 RESTful API 端点
- 验证业务规则和状态流转
- 覆盖错误场景和边界条件

## 部署配置

### 开发环境
- 使用 Docker Compose 编排服务
- 包含 MySQL、Redis、后端API、前端应用

### 生产环境
- Docker 容器化部署
- Nginx 反向代理和负载均衡
- 数据库主从复制配置

## 重要文档

- `docs/entities.md`: 实体定义和属性
- `docs/relationships.md`: 实体关系和外键约束
- `docs/rules.md`: 业务规则和数据验证
- `docs/design.md`: 系统架构和 API 设计

## 开发注意事项

- 所有配置通过环境变量加载，严禁硬编码
- 敏感数据 (身份证号等) 需要加密存储
- 关键业务操作需要记录审计日志
- API 请求必须进行参数验证和权限检查