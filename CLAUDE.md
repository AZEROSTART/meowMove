# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build ./...      # 最快的编译检查（无需 DB）
make run            # 启动服务（需先配置 DB 并跑过 migrate-up）
make build          # 编译到 bin/server
make test           # 跑所有测试
make tidy           # go mod tidy
make migrate-up     # 执行所有 DB 迁移（含 migration 00008 的 seed 数据）
make migrate-down   # 回滚一步
make migrate-status # 查看迁移状态
make migrate-create # 交互式创建新迁移文件
```

覆盖 DB 连接：`DB_DSN="host=... ..." make migrate-up`

**注意**：seed 数据包含在 `migrations/00008_seed_config_data.sql`，`make migrate-up` 执行后自动写入，无需单独步骤。

## Module

Go 模块名：`github.com/meowmove/backend`

## Architecture

**模块化单体 + 进程内事件总线。** 各模块只通过接口和事件通信，为后期按需拆成独立服务保留边界。

### 核心事件流

```
POST /activities → activity.Service.Upload()
  → InsertIgnoreDuplicate (device_activity_id 唯一索引去重)
  → bus.Publish(ActivityRecorded)          ← 同步调用，在同一 goroutine 内执行
      → reward.Engine.onActivity()   — 查 REWARD_RULE → 写 TRANSACTION
```

事件总线（`pkg/event/bus.go`）是**同步**的：handler 在 publisher 的 goroutine 里执行，奖励写入在同一次 HTTP 请求内完成。后期可替换为 NATS/Kafka 而不改业务代码。

### 目录结构

```
cmd/server/main.go          # 组装所有依赖、注册路由、启动服务
internal/
  auth/                     # JWT 签发/刷新，User 表，手机号/三方登录
  activity/                 # 运动接入：上报、去重、手动补录限流
  reward/                   # 奖励引擎（事件驱动）、钱包余额、流水
  pet/                      # 猫咪状态：饱食度读时计算、亲密度/等级
  economy/                  # 商店目录、购买（事务扣款+加库存）、库存
  progress/                 # Streak、周统计
  config/                   # Viper 配置加载（config/app.yaml）
pkg/
  db/postgres.go            # 连接池
  event/bus.go              # 进程内同步事件总线
  middleware/               # JWT 鉴权、RequestID、ErrorHandler
migrations/                 # Goose SQL 迁移（00001~00008）
config/app.yaml             # 服务配置
../api/openapi.yaml         # OpenAPI 3.1 规范（三端统一协议，source of truth）
```

### 关键设计决策

**货币一致性**：`wallets` 表无余额字段，余额 = `SELECT SUM(amount) FROM transactions WHERE wallet_id=?`。每笔消费在同一 DB 事务内写 TRANSACTION 并校验余额不为负。

**饱食度衰减**：读时计算（`current = stored_satiety - decay_per_hour × elapsed_hours`），不做定时写入。仅在喂食/玩耍时才落库最新值（连同 `satiety_updated_at` 时间戳）。衰减率和上限存在 `pet_species.default_state` JSONB 列。

**活动去重（R5）**：`activity_records(user_id, device_activity_id)` 唯一索引，HealthKit 上报时带原始 UUID，重复上报 `ON CONFLICT DO NOTHING` 静默忽略（`saved` 字段反映实际写入数）。手动补录每日上限写在 `reward_rules.bonus.daily_manual_cap`，在 `activity.Service` 里强制执行。

**配置热更新**：`reward_rules` 和 `items` 从 DB 读，`reward.Engine` 内置 5 分钟内存缓存（`sync.RWMutex` 保护）。调参只需改 DB 行，无需重新部署。

**错误处理**：handler 调用 `c.Error(mw.NewBadRequest(...))` 等，由全局 `ErrorHandler` 中间件统一序列化为 `{"error": "..."}` JSON 响应。不要在 handler 里直接 `c.JSON` 错误，保持一致。

### API 路由

`GET /health` 在根路径（无 `/api/v1` 前缀），其余全部在 `/api/v1/`：

| 路由 | 说明 |
|---|---|
| `POST /auth/login` | 手机号/Apple/Google 登录，返回 JWT 对 |
| `POST /auth/refresh` | 刷新 token（token rotation，旧 token 立即失效） |
| `POST /activities` | 批量上报运动记录（含幂等 key，自动触发奖励计算） |
| `GET /activities?date=YYYY-MM-DD` | 查询某日记录 |
| `GET /wallet` | 小鱼干余额 |
| `GET /wallet/transactions` | 流水分页（limit/offset） |
| `GET /pet` | 猫咪状态（饱食度实时计算） |
| `POST /pet/feed` | 喂食（消耗库存道具 → 更新猫咪状态） |
| `POST /pet/play` | 玩耍（消耗库存道具 → 更新猫咪状态） |
| `GET /shop/items` | 商品目录 |
| `POST /shop/purchase` | 购买道具（余额+库存原子事务） |
| `GET /inventory` | 用户持有道具 |
| `GET /progress/streak` | 连续打卡 |
| `GET /progress/summary?period=week&date=YYYY-MM-DD` | 周统计 |

完整的请求/响应 schema 见 `../api/openapi.yaml`（三端共用，由 codegen 统一生成各端 SDK）：
- iOS Swift：`create-api generate ../api/openapi.yaml --output ./ios_client --module MeowMoveAPI`
- TypeScript：`npx openapi-typescript ../api/openapi.yaml -o src/types/api.d.ts`

**修改接口协议时，先改 `../api/openapi.yaml`，再同步到后端实现。**

### 设计红线（PRD §2，代码需始终遵守）

- **R1**：小鱼干只能从 `activity_reward` / `daily_goal_bonus` 类型的 TRANSACTION 获得，禁止其他充值入口
- **R2**：猫永远不会死——饱食度只影响外观，`pet` 表和 `pet.Service` 里不得有任何惩罚/死亡逻辑
- **R5**：手动补录（`source=manual`）在 `activity.Service.enforceManualCap()` 里有每日上限，系统健康数据（HealthKit）优先

### 数据库迁移顺序

```
00001 users + refresh_tokens
00002 currencies + wallets + transactions
00003 reward_rules
00004 activity_records
00005 pet_species + pets
00006 item_categories + items + inventory_items
00007 streaks + progress_snapshots
00008 seed 初始数据（货币 fish_treat、猫物种 cat、奖励规则、基础道具）
```
