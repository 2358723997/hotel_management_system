# 酒店民宿智能管理系统 - 项目设计文档

## 概述
本文档记录了项目的整体架构设计、技术选型、模块划分和核心流程设计。

## 系统架构

### 整体架构图
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用      │    │   后端API       │    │   数据库        │
│   (React)       │◄──►│   (Go/Python)   │◄──►│   (MySQL)       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   移动端        │    │   缓存层        │    │   文件存储      │
│   (小程序)      │    │   (Redis)       │    │   (对象存储)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 技术栈选型

#### 后端技术栈
- **首选语言**: Go (Golang)
  - **Web框架**: chi 或 gin (轻量级，高性能)
  - **ORM**: gorm (数据库操作)
  - **认证**: JWT (JSON Web Tokens)
  - **配置管理**: viper
  - **日志**: log/slog (结构化日志)
  - **测试**: testing + testify

- **备选语言**: Python
  - **Web框架**: Flask
  - **ORM**: SQLAlchemy
  - **序列化**: Marshmallow
  - **认证**: Flask-JWT-Extended
  - **迁移**: Flask-Migrate

#### 前端技术栈
- **框架**: React
- **UI库**: shadcn/ui + Tailwind CSS
- **状态管理**: React Context API (中小型应用) / Redux Toolkit (大型应用)
- **构建工具**: Vite
- **类型安全**: TypeScript
- **路由**: React Router

#### 数据库
- **主数据库**: MySQL
  - 成熟稳定，社区活跃
  - 良好的事务支持
  - 丰富的工具生态
  - JSON 类型支持（MySQL 5.7+）

- **测试数据库**: SQLite (内存模式)
  - 快速测试执行
  - 零配置部署
  - 适合单元测试和集成测试

- **缓存**: Redis
  - 会话存储
  - 热点数据缓存
  - 分布式锁

#### 部署与运维
- **容器化**: Docker + Docker Compose
- **反向代理**: Nginx
- **监控**: 基础日志监控 + 健康检查

## 模块划分

### 后端模块结构
```
backend/
├── cmd/
│   └── server/           # 应用入口
│       └── main.go
├── internal/
│   ├── handler/          # HTTP 请求处理器
│   │   ├── property.go   # 房源管理
│   │   ├── room.go       # 房间管理
│   │   ├── order.go      # 订单管理
│   │   ├── customer.go   # 客户管理
│   │   ├── payment.go    # 支付管理
│   │   └── auth.go       # 认证授权
│   ├── service/          # 业务逻辑层
│   │   ├── property_service.go
│   │   ├── room_service.go
│   │   ├── order_service.go
│   │   ├── pricing_service.go  # 价格计算
│   │   └── report_service.go   # 报表生成
│   ├── repository/       # 数据访问层
│   │   ├── property_repo.go
│   │   ├── room_repo.go
│   │   ├── order_repo.go
│   │   └── customer_repo.go
│   ├── model/            # 数据模型
│   │   ├── property.go
│   │   ├── room.go
│   │   ├── order.go
│   │   └── customer.go
│   └── middleware/       # 中间件
│       ├── auth.go       # 认证中间件
│       ├── logging.go    # 日志中间件
│       └── validation.go # 参数验证
├── pkg/                  # 公共库
│   ├── database/         # 数据库连接
│   ├── config/           # 配置管理
│   ├── jwt/              # JWT 工具
│   └── utils/            # 工具函数
├── migrations/           # 数据库迁移脚本
├── configs/              # 配置文件
└── scripts/              # 部署脚本
```

### 前端模块结构
```
frontend/
├── public/               # 静态资源
├── src/
│   ├── components/       # 可复用组件
│   │   ├── ui/          # shadcn/ui 组件
│   │   ├── forms/       # 表单组件
│   │   ├── tables/      # 表格组件
│   │   └── charts/      # 图表组件
│   ├── pages/           # 页面组件
│   │   ├── dashboard/   # 仪表板
│   │   ├── properties/  # 房源管理
│   │   ├── rooms/       # 房间管理
│   │   ├── orders/      # 订单管理
│   │   ├── customers/   # 客户管理
│   │   └── reports/     # 报表页面
│   ├── hooks/           # 自定义 Hooks
│   │   ├── useAuth.ts
│   │   ├── useApi.ts
│   │   └── useLocalStorage.ts
│   ├── services/        # API 服务
│   │   ├── api.ts
│   │   ├── auth.ts
│   │   ├── property.ts
│   │   └── order.ts
│   ├── store/           # 状态管理
│   │   ├── authStore.ts
│   │   ├── propertyStore.ts
│   │   └── orderStore.ts
│   ├── types/           # TypeScript 类型定义
│   │   ├── property.ts
│   │   ├── room.ts
│   │   ├── order.ts
│   │   └── customer.ts
│   ├── utils/           # 工具函数
│   │   ├── date.ts
│   │   ├── format.ts
│   │   └── validation.ts
│   ├── App.tsx
│   └── main.tsx
├── tailwind.config.js
├── tsconfig.json
└── vite.config.ts
```

## API 设计

### RESTful API 端点

#### 认证相关
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 用户登出
- `POST /api/auth/refresh` - 刷新令牌

#### 房源管理
- `GET /api/properties` - 获取房源列表
- `POST /api/properties` - 创建房源
- `GET /api/properties/{id}` - 获取房源详情
- `PUT /api/properties/{id}` - 更新房源
- `DELETE /api/properties/{id}` - 删除房源

#### 房间管理
- `GET /api/rooms` - 获取房间列表
- `POST /api/rooms` - 创建房间
- `GET /api/rooms/{id}` - 获取房间详情
- `PUT /api/rooms/{id}` - 更新房间
- `PATCH /api/rooms/{id}/status` - 更新房间状态

#### 订单管理
- `GET /api/orders` - 获取订单列表
- `POST /api/orders` - 创建订单
- `GET /api/orders/{id}` - 获取订单详情
- `PUT /api/orders/{id}` - 更新订单
- `PATCH /api/orders/{id}/status` - 更新订单状态
- `POST /api/orders/{id}/cancel` - 取消订单

#### 客户管理
- `GET /api/customers` - 获取客户列表
- `POST /api/customers` - 创建客户
- `GET /api/customers/{id}` - 获取客户详情
- `PUT /api/customers/{id}` - 更新客户

#### 支付管理
- `POST /api/payments` - 创建支付记录
- `GET /api/payments/{id}` - 获取支付详情
- `POST /api/payments/{id}/refund` - 退款操作

### API 响应格式
```typescript
{
  "success": boolean,
  "data": any,
  "message": string,
  "code": number
}
```

## 核心流程设计

### 订单创建流程
1. **前端**: 用户选择房源、房型、入住日期
2. **前端**: 调用价格计算 API 获取实时价格
3. **前端**: 用户填写客户信息并提交订单
4. **后端**: 验证房间可用性
5. **后端**: 创建订单记录
6. **后端**: 根据配置自动或人工确认订单
7. **后端**: 锁定相关房间
8. **后端**: 发送确认通知

### 入住办理流程
1. **前端**: 扫描客户身份证或手动输入
2. **前端**: 调用身份证验证 API
3. **前端**: 选择订单办理入住
4. **后端**: 验证订单状态和支付状态
5. **后端**: 创建入住记录
6. **后端**: 更新房间状态为 occupied
7. **后端**: 生成电子钥匙/门锁密码

### 价格计算流程
1. **输入**: 房型ID、入住日期、离店日期
2. **查询**: 获取房型基础价格
3. **查询**: 获取适用价格规则（节假日、促销等）
4. **计算**: 按优先级应用价格规则
5. **计算**: 总价 = (最终单价 × 入住晚数)
6. **返回**: 详细价格明细和总价

## 数据库设计

### 关键表设计原则
- 所有表包含 `id` (UUID)、`created_time`、`updated_time`
- 使用外键约束确保数据完整性
- 重要业务表采用软删除
- 合理使用索引优化查询性能

### 核心索引策略
- 订单表: `(property_id, status)`, `(customer_id, created_time)`
- 房间表: `(property_id, room_number)`, `(property_id, status)`
- 价格规则表: `(room_type_id, start_date, end_date)`

### 测试数据库配置
- **开发环境**: MySQL 8.0+
- **测试环境**: SQLite 内存数据库
  - 连接字符串: `file::memory:?cache=shared`
  - 自动创建测试数据
  - 测试完成后自动清理

## 安全设计

### 认证授权
- 使用 JWT 进行无状态认证
- 基于角色的访问控制 (RBAC)
- 密码使用 bcrypt 加密存储
- 会话超时机制

### 数据安全
- 敏感数据加密存储（身份证号等）
- API 请求参数验证
- SQL 注入防护
- XSS 防护

### 操作审计
- 记录关键业务操作日志
- 用户登录日志
- 数据修改历史

## 部署架构

### 开发环境
- 使用 Docker Compose 编排所有服务
- 包含 MySQL、Redis、后端API、前端应用

### 生产环境
- 使用 Docker 容器化部署
- Nginx 作为反向代理和负载均衡
- 数据库主从复制
- 定期备份策略

## 监控与日志

### 应用监控
- 健康检查端点
- 性能指标收集
- 错误率监控

### 日志策略
- 结构化日志记录
- 按级别分类（DEBUG、INFO、WARN、ERROR）
- 关键业务操作审计日志

---
*文档版本: 1.0*
*最后更新: 2024年11月25日*