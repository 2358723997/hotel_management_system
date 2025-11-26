# 酒店民宿智能管理系统 - 实体文档

## 概述
本文档定义了酒店民宿智能管理系统中涉及的所有核心数据实体。

## 实体列表

### 1. 房源管理模块

#### Property (房源)
- **描述**: 代表一个民宿或酒店分店
- **属性**:
  - `id`: string (主键) - 房源唯一标识
  - `name`: string - 房源名称
  - `address`: string - 详细地址
  - `phone`: string - 联系电话
  - `description`: string - 房源描述
  - `status`: enum(active, inactive) - 房源状态
  - `created_time`: datetime - 创建时间
  - `updated_time`: datetime - 更新时间

#### RoomType (房型)
- **描述**: 定义房间的类型和基础配置
- **属性**:
  - `id`: string (主键) - 房型唯一标识
  - `property_id`: string (外键) - 所属房源ID
  - `name`: string - 房型名称 (如: 大床房、双床房、套房)
  - `description`: string - 房型描述
  - `bed_type`: string - 床型 (如: 大床、双床)
  - `bed_count`: int - 床数
  - `max_guests`: int - 最大入住人数
  - `area`: float - 面积(平方米)
  - `base_price`: decimal - 基础价格
  - `amenities`: json - 设施配置
  - `created_time`: datetime - 创建时间

#### Room (房间)
- **描述**: 具体的房间实例
- **属性**:
  - `id`: string (主键) - 房间唯一标识
  - `property_id`: string (外键) - 所属房源ID
  - `room_type_id`: string (外键) - 房型ID
  - `room_number`: string - 房间号
  - `floor`: string - 楼层
  - `status`: enum(available, booked, occupied, maintenance) - 房间状态
  - `images`: json - 房间图片列表
  - `created_time`: datetime - 创建时间

### 2. 订单管理模块

#### Order (订单)
- **描述**: 客户预订订单
- **属性**:
  - `id`: string (主键) - 订单唯一标识
  - `customer_id`: string (外键) - 客户ID
  - `property_id`: string (外键) - 房源ID
  - `order_number`: string - 订单号
  - `status`: enum(pending, confirmed, paid, checked_in, checked_out, cancelled) - 订单状态
  - `check_in_date`: date - 入住日期
  - `check_out_date`: date - 离店日期
  - `total_amount`: decimal - 订单总金额
  - `guest_count`: int - 入住人数
  - `special_requests`: string - 特殊要求
  - `confirmation_method`: enum(auto, manual) - 确认方式
  - `created_time`: datetime - 创建时间

#### OrderItem (订单项)
- **描述**: 订单中的具体房间预订项
- **属性**:
  - `id`: string (主键) - 订单项唯一标识
  - `order_id`: string (外键) - 订单ID
  - `room_id`: string (外键) - 房间ID
  - `room_type_id`: string (外键) - 房型ID
  - `price`: decimal - 实际价格
  - `nights`: int - 入住晚数
  - `subtotal`: decimal - 小计金额

### 3. 客户管理模块

#### Customer (客户)
- **描述**: 客户信息
- **属性**:
  - `id`: string (主键) - 客户唯一标识
  - `name`: string - 姓名
  - `phone`: string - 手机号
  - `email`: string - 邮箱
  - `id_card`: string - 身份证号
  - `id_card_image`: string - 身份证照片
  - `preferences`: json - 偏好设置
  - `total_orders`: int - 总订单数
  - `total_spent`: decimal - 总消费金额
  - `created_time`: datetime - 创建时间

#### CustomerTag (客户标签)
- **描述**: 客户分类标签
- **属性**:
  - `id`: string (主键) - 标签唯一标识
  - `name`: string - 标签名称 (如: 常客、VIP、商务客户)
  - `description`: string - 标签描述
  - `color`: string - 标签颜色

### 4. 入住管理模块

#### CheckIn (入住记录)
- **描述**: 客户入住登记
- **属性**:
  - `id`: string (主键) - 入住记录唯一标识
  - `order_id`: string (外键) - 订单ID
  - `room_id`: string (外键) - 房间ID
  - `customer_id`: string (外键) - 客户ID
  - `check_in_time`: datetime - 实际入住时间
  - `check_in_staff`: string - 办理入住员工
  - `id_verified`: boolean - 身份证是否已验证
  - `digital_key`: string - 电子钥匙/门锁密码
  - `status`: enum(active, completed) - 入住状态

#### CheckOut (退房记录)
- **描述**: 客户退房结算
- **属性**:
  - `id`: string (主键) - 退房记录唯一标识
  - `check_in_id`: string (外键) - 入住记录ID
  - `check_out_time`: datetime - 实际退房时间
  - `check_out_staff`: string - 办理退房员工
  - `additional_charges`: decimal - 额外费用
  - `refund_amount`: decimal - 退款金额
  - `final_amount`: decimal - 最终结算金额
  - `payment_method`: string - 支付方式

### 5. 财务管理模块

#### Payment (支付记录)
- **描述**: 支付交易记录
- **属性**:
  - `id`: string (主键) - 支付记录唯一标识
  - `order_id`: string (外键) - 订单ID
  - `amount`: decimal - 支付金额
  - `payment_method`: enum(wechat, alipay, cash, card) - 支付方式
  - `payment_status`: enum(pending, success, failed, refunded) - 支付状态
  - `transaction_id`: string - 交易ID
  - `paid_time`: datetime - 支付时间

#### Bill (账单)
- **描述**: 费用明细账单
- **属性**:
  - `id`: string (主键) - 账单唯一标识
  - `order_id`: string (外键) - 订单ID
  - `room_charges`: decimal - 房费
  - `additional_charges`: decimal - 额外费用
  - `discount_amount`: decimal - 优惠金额
  - `tax_amount`: decimal - 税费
  - `total_amount`: decimal - 总金额
  - `status`: enum(unpaid, paid, refunded) - 账单状态

#### RevenueReport (收入报表)
- **描述**: 收入统计报表
- **属性**:
  - `id`: string (主键) - 报表唯一标识
  - `property_id`: string (外键) - 房源ID
  - `report_type`: enum(daily, weekly, monthly) - 报表类型
  - `report_date`: date - 报表日期
  - `total_revenue`: decimal - 总收入
  - `room_revenue`: decimal - 房费收入
  - `additional_revenue`: decimal - 额外收入
  - `occupancy_rate`: float - 入住率
  - `created_time`: datetime - 生成时间

### 6. 价格管理模块

#### PriceRule (价格规则)
- **描述**: 动态价格规则
- **属性**:
  - `id`: string (主键) - 规则唯一标识
  - `room_type_id`: string (外键) - 房型ID
  - `start_date`: date - 生效开始日期
  - `end_date`: date - 生效结束日期
  - `price`: decimal - 调整后价格
  - `rule_type`: enum(holiday, weekday, weekend, special) - 规则类型
  - `description`: string - 规则描述

#### Promotion (促销活动)
- **描述**: 促销优惠活动
- **属性**:
  - `id`: string (主键) - 促销活动唯一标识
  - `name`: string - 活动名称
  - `description`: string - 活动描述
  - `discount_type`: enum(percentage, fixed_amount) - 优惠类型
  - `discount_value`: decimal - 优惠值
  - `start_time`: datetime - 开始时间
  - `end_time`: datetime - 结束时间
  - `min_nights`: int - 最小入住晚数
  - `status`: enum(active, inactive) - 活动状态

### 7. 系统管理模块

#### User (用户)
- **描述**: 系统用户
- **属性**:
  - `id`: string (主键) - 用户唯一标识
  - `username`: string - 用户名
  - `email`: string - 邮箱
  - `password_hash`: string - 密码哈希
  - `name`: string - 真实姓名
  - `phone`: string - 手机号
  - `role_id`: string (外键) - 角色ID
  - `property_id`: string (外键) - 所属房源ID
  - `status`: enum(active, inactive) - 用户状态
  - `last_login_time`: datetime - 最后登录时间

#### Role (角色)
- **描述**: 用户角色
- **属性**:
  - `id`: string (主键) - 角色唯一标识
  - `name`: string - 角色名称 (如: admin, manager, staff)
  - `description`: string - 角色描述

#### Permission (权限)
- **描述**: 系统权限
- **属性**:
  - `id`: string (主键) - 权限唯一标识
  - `name`: string - 权限名称
  - `description`: string - 权限描述
  - `resource`: string - 资源类型
  - `action`: string - 操作类型

### 8. 关联表

#### CustomerTagMapping (客户标签映射)
- **描述**: 客户与标签的多对多关系
- **属性**:
  - `customer_id`: string (外键) - 客户ID
  - `tag_id`: string (外键) - 标签ID

#### RolePermission (角色权限映射)
- **描述**: 角色与权限的多对多关系
- **属性**:
  - `role_id`: string (外键) - 角色ID
  - `permission_id`: string (外键) - 权限ID

---
*文档版本: 1.0*
*最后更新: 2024年11月25日*