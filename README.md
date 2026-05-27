# 销售承诺到期预警 API

销售承诺到期预警系统后端服务，提供销售承诺管理、履行证据跟踪、提醒调度、延期请求、升级案例和风险汇总等功能。

## 技术栈

- **语言**: Go 1.21
- **Web框架**: Gin
- **数据库**: PostgreSQL 15
- **ORM**: GORM
- **配置管理**: Viper

## 项目结构

```
.
├── config.yaml              # 配置文件
├── docker-compose.yml       # Docker Compose 配置
├── go.mod                   # Go 模块定义
├── migrations/              # 数据库迁移脚本
│   ├── 001_init_schema.up.sql
│   └── 001_init_schema.down.sql
└── src/
    ├── cmd/
    │   └── server/
    │       └── main.go      # 应用程序入口
    ├── internal/
    │   ├── config/          # 配置管理
    │   ├── handler/         # HTTP 处理器
    │   ├── middleware/      # 中间件
    │   ├── models/          # 数据模型
    │   ├── repository/      # 数据访问层
    │   ├── router/          # 路由配置
    │   └── service/         # 业务逻辑层
    ├── pkg/
    │   └── database/        # 数据库初始化
    └── tests/               # 测试文件
```

## 核心实体

### 1. SalesCommitment (销售承诺)
- commitmentNo: 承诺编号
- customerAlias: 客户别名
- opportunityNo: 商机编号
- commitmentKind: 承诺类型
- promisedBy: 承诺人
- promisedAt: 承诺时间
- dueAt: 到期时间
- impactLevel: 影响级别 (high/medium/low)

### 2. FulfillmentProof (履行证据)
- proofNo: 证据编号
- commitmentNo: 承诺编号
- proofChannel: 证据渠道
- customerAcknowledged: 客户确认标志
- providedAt: 提供时间
- proofSummary: 证据摘要

### 3. ReminderSchedule (提醒计划)
- scheduleNo: 计划编号
- commitmentNo: 承诺编号
- remindAt: 提醒时间
- reminderReason: 提醒原因
- sentFlag: 发送标志
- acknowledgedAt: 确认时间

### 4. DeferralRequest (延期请求)
- requestNo: 请求编号
- commitmentNo: 承诺编号
- oldDueAt: 原到期时间
- requestedDueAt: 请求到期时间
- reasonText: 延期原因
- approvedAt: 批准时间

### 5. EscalationCase (升级案例)
- caseNo: 案例编号
- commitmentNo: 承诺编号
- escalationLevel: 升级等级
- triggeredByRule: 触发规则
- ownerManager: 负责经理
- closedAt: 关闭时间

### 6. RiskRollup (风险汇总)
- rollupNo: 汇总编号
- customerAlias: 客户别名
- overdueHighImpact: 高影响逾期数
- openCommitments: 开放承诺数
- nextDueAt: 下次到期时间
- calculatedAt: 计算时间

## 业务规则

### 1. 提醒生成
- 承诺创建时自动生成提醒
- 提醒时间 = 到期时间 - 3天

### 2. 升级规则
- 高影响承诺逾期时自动创建升级案例
- 延期超过两次时提高升级等级

### 3. 关闭规则
- 只有存在客户确认的证据时才能关闭承诺

### 4. 联动规则
- 新增证据影响承诺状态和风险汇总
- 延期批准后重新安排提醒计划

## API 接口

### 承诺管理
- `POST /api/v1/commitments` - 创建承诺
- `GET /api/v1/commitments` - 列表查询
- `GET /api/v1/commitments/:id` - 获取详情
- `PUT /api/v1/commitments/:id` - 更新承诺
- `DELETE /api/v1/commitments/:id` - 删除承诺
- `POST /api/v1/commitments/no/:commitmentNo/close` - 关闭承诺
- `GET /api/v1/commitments/overdue` - 获取逾期承诺
- `GET /api/v1/commitments/high-impact-overdue` - 获取高影响逾期承诺

### 证据管理
- `POST /api/v1/proofs` - 创建证据
- `GET /api/v1/proofs` - 列表查询
- `GET /api/v1/proofs/:id` - 获取详情
- `PUT /api/v1/proofs/:id` - 更新证据
- `DELETE /api/v1/proofs/:id` - 删除证据

### 提醒管理
- `POST /api/v1/reminders` - 创建提醒
- `GET /api/v1/reminders` - 列表查询
- `POST /api/v1/reminders/send-pending` - 发送待发送提醒

### 延期管理
- `POST /api/v1/deferrals` - 创建延期请求
- `GET /api/v1/deferrals` - 列表查询
- `POST /api/v1/deferrals/no/:requestNo/approve` - 批准延期
- `POST /api/v1/deferrals/no/:requestNo/reject` - 拒绝延期

### 升级管理
- `POST /api/v1/escalations` - 创建升级案例
- `GET /api/v1/escalations` - 列表查询
- `POST /api/v1/escalations/no/:caseNo/close` - 关闭升级

### 风险汇总
- `GET /api/v1/rollups` - 列表查询
- `GET /api/v1/rollups/customer/:customerAlias` - 按客户查询
- `POST /api/v1/rollups/recalculate` - 重新计算

### 到期计算
- `POST /api/v1/due-calculation/check-overdue` - 检查逾期
- `POST /api/v1/due-calculation/process-reminders` - 处理提醒
- `POST /api/v1/due-calculation/seed` - 初始化数据

## 快速开始

### 1. 启动数据库

```bash
docker-compose up -d
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 运行应用

```bash
go run src/cmd/server/main.go
```

### 4. 运行测试

```bash
go test ./src/tests/...
```

## 配置说明

配置文件 `config.yaml`:

```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 5432
  user: sales_user
  password: sales_pass
  dbname: sales_commitment
  sslmode: disable

reminder:
  advance_days: 3
```

## 测试覆盖

测试覆盖以下场景：
- 高影响逾期承诺检测
- 无客户确认不可关闭承诺
- 延期批准后重新安排提醒
- 延期超过两次提高升级等级

## 许可证

Apache License 2.0
