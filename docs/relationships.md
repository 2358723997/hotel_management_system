# 酒店民宿智能管理系统 - 关系文档

## 概述
本文档定义了系统中各实体之间的关联关系，特别是数据库层面的关系。

## 实体关系图

```
Property (房源) 1:N RoomType (房型) 1:N Room (房间)
    |                    |                    |
    |                    |                    |
    |                    |                    |
Customer (客户) 1:N Order (订单) 1:N OrderItem (订单项) N:1 Room (房间)
    |                    |                    |
    |                    |                    |
    |                    |                    |
CustomerTagMapping (客户标签映射) N:N CustomerTag (客户标签)
    |                    |
    |                    |
    |                    |
Order (订单) 1:1 CheckIn (入住记录) 1:1 CheckOut (退房记录)
    |                    |                    |
    |                    |                    |
    |                    |                    |
Order (订单) 1:N Payment (支付记录) 1:1 Bill (账单)
    |                    |                    |
    |                    |                    |
    |                    |                    |
Property (房源) 1:N RevenueReport (收入报表)
    |                    |
    |                    |
    |                    |
RoomType (房型) 1:N PriceRule (价格规则)
    |                    |
    |                    |
    |                    |
User (用户) N:1 Role (角色) N:N Permission (权限)
```

## 详细关系描述

### 1. 房源管理模块关系

#### Property ↔ RoomType (1:N)
- **关系类型**: 一对多
- **描述**: 一个房源可以有多个房型
- **外键**: `RoomType.property_id` → `Property.id`
- **业务含义**: 房源作为房型的容器，定义不同房型的分类

#### RoomType ↔ Room (1:N)
- **关系类型**: 一对多
- **描述**: 一个房型可以有多个具体的房间
- **外键**: `Room.room_type_id` → `RoomType.id`
- **业务含义**: 房型定义房间的规格，房间是房型的实例

#### Property ↔ Room (1:N)
- **关系类型**: 一对多
- **描述**: 一个房源包含多个房间
- **外键**: `Room.property_id` → `Property.id`
- **业务含义**: 房源是房间的物理归属地

### 2. 订单管理模块关系

#### Customer ↔ Order (1:N)
- **关系类型**: 一对多
- **描述**: 一个客户可以有多个订单
- **外键**: `Order.customer_id` → `Customer.id`
- **业务含义**: 客户是订单的发起者

#### Order ↔ OrderItem (1:N)
- **关系类型**: 一对多
- **描述**: 一个订单可以包含多个订单项（预订多个房间）
- **外键**: `OrderItem.order_id` → `Order.id`
- **业务含义**: 订单项是订单的明细，记录具体预订的房间

#### OrderItem ↔ Room (N:1)
- **关系类型**: 多对一
- **描述**: 一个订单项对应一个房间，一个房间可以被多个订单项预订（在不同时间段）
- **外键**: `OrderItem.room_id` → `Room.id`
- **业务含义**: 订单项锁定特定房间的特定时间段

#### Order ↔ Property (N:1)
- **关系类型**: 多对一
- **描述**: 一个订单属于一个房源
- **外键**: `Order.property_id` → `Property.id`
- **业务含义**: 订单与具体的房源关联

### 3. 客户管理模块关系

#### Customer ↔ CustomerTag (N:N)
- **关系类型**: 多对多
- **描述**: 一个客户可以有多个标签，一个标签可以标记多个客户
- **关联表**: `CustomerTagMapping`
- **外键**:
  - `CustomerTagMapping.customer_id` → `Customer.id`
  - `CustomerTagMapping.tag_id` → `CustomerTag.id`
- **业务含义**: 客户分类和标签化管理

### 4. 入住管理模块关系

#### Order ↔ CheckIn (1:1)
- **关系类型**: 一对一
- **描述**: 一个订单对应一个入住记录
- **外键**: `CheckIn.order_id` → `Order.id`
- **业务含义**: 入住记录是订单的实际执行

#### CheckIn ↔ CheckOut (1:1)
- **关系类型**: 一对一
- **描述**: 一个入住记录对应一个退房记录
- **外键**: `CheckOut.check_in_id` → `CheckIn.id`
- **业务含义**: 退房记录是入住记录的结束

#### CheckIn ↔ Room (N:1)
- **关系类型**: 多对一
- **描述**: 一个入住记录对应一个房间
- **外键**: `CheckIn.room_id` → `Room.id`
- **业务含义**: 入住记录指定实际入住的房间

#### CheckIn ↔ Customer (N:1)
- **关系类型**: 多对一
- **描述**: 一个入住记录对应一个客户
- **外键**: `CheckIn.customer_id` → `Customer.id`
- **业务含义**: 入住记录记录实际入住的客户

### 5. 财务管理模块关系

#### Order ↔ Payment (1:N)
- **关系类型**: 一对多
- **描述**: 一个订单可以有多次支付记录（如预付款、尾款）
- **外键**: `Payment.order_id` → `Order.id`
- **业务含义**: 支付记录跟踪订单的资金流动

#### Order ↔ Bill (1:1)
- **关系类型**: 一对一
- **描述**: 一个订单对应一个账单
- **外键**: `Bill.order_id` → `Order.id`
- **业务含义**: 账单是订单的费用明细汇总

#### Property ↔ RevenueReport (1:N)
- **关系类型**: 一对多
- **描述**: 一个房源可以生成多个收入报表
- **外键**: `RevenueReport.property_id` → `Property.id`
- **业务含义**: 收入报表按房源维度统计

### 6. 价格管理模块关系

#### RoomType ↔ PriceRule (1:N)
- **关系类型**: 一对多
- **描述**: 一个房型可以有多个价格规则
- **外键**: `PriceRule.room_type_id` → `RoomType.id`
- **业务含义**: 价格规则基于房型设置

### 7. 系统管理模块关系

#### User ↔ Role (N:1)
- **关系类型**: 多对一
- **描述**: 多个用户属于同一个角色
- **外键**: `User.role_id` → `Role.id`
- **业务含义**: 用户权限通过角色管理

#### Role ↔ Permission (N:N)
- **关系类型**: 多对多
- **描述**: 一个角色可以有多个权限，一个权限可以分配给多个角色
- **关联表**: `RolePermission`
- **外键**:
  - `RolePermission.role_id` → `Role.id`
  - `RolePermission.permission_id` → `Permission.id`
- **业务含义**: 权限的灵活分配

#### User ↔ Property (N:1)
- **关系类型**: 多对一
- **描述**: 一个用户属于一个房源（员工管理）
- **外键**: `User.property_id` → `Property.id`
- **业务含义**: 用户的工作范围限定在特定房源

## 关键约束条件

### 唯一性约束
- `Room.room_number` + `Room.property_id`: 同一房源内房间号唯一
- `Order.order_number`: 订单号全局唯一
- `Customer.phone`: 客户手机号唯一（用于客户识别）
- `Customer.id_card`: 客户身份证号唯一
- `User.username`: 用户名全局唯一

### 外键约束
- 所有外键关系都设置级联删除策略
- 重要业务数据（如订单、支付记录）采用软删除

### 数据完整性约束
- 订单状态必须遵循状态机流转
- 入住记录必须关联有效订单
- 支付金额必须与订单金额匹配
- 房间状态必须与订单状态一致

---
*文档版本: 1.0*
*最后更新: 2024年11月25日*