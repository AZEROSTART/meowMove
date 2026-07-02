# MeowMove API 接口测试报告

**测试时间**: 2026-07-03  
**服务地址**: `http://localhost:8080`  
**测试用户**: `+8613800138001` (phone 登录)  
**协议基准**: `api/openapi.yaml`

---

## 测试总览

| 分类 | 通过 | 偏差/Bug |
|---|---|---|
| Auth | 4/5 | 1 Bug |
| Activities | 5/5 | — |
| Wallet | 2/2 | 1 Bug（联动）|
| Pet | 3/3 | — |
| Shop | 4/4 | — |
| Inventory | 1/1 | — |
| Progress | 2/4 | 1 Bug + 2 偏差 |
| System | 1/1 | — |

---

## 通过项

### Auth
| 接口 | 场景 | 期望 | 实际 |
|---|---|---|---|
| `POST /auth/login` | phone 登录 | 200 + token pair | ✅ 200 |
| `POST /auth/login` | 缺少 provider 字段 | 400 | ✅ 400 |
| `POST /auth/refresh` | 有效 refresh_token | 200 + 新 token pair（旧 token 轮换） | ✅ 200 |
| `POST /auth/refresh` | 无效 refresh_token | 401 | ✅ 401 |

### Activities
| 接口 | 场景 | 期望 | 实际 |
|---|---|---|---|
| `POST /activities` | healthkit 上报 2 条 | 201, saved=2 | ✅ 201, saved=2 |
| `POST /activities` | 重复 device_activity_id 幂等 | 201, saved=0 | ✅ 201, saved=0 |
| `POST /activities` | manual source 在限额内 | 201, saved=1 | ✅ 201 |
| `POST /activities` | occurred_at 未来时间 | 400 | ✅ 400 |
| `POST /activities` | records 为空数组 | 400 | ✅ 400 |
| `POST /activities` | 无 token | 401 | ✅ 401 |
| `GET /activities?date=2026-07-02` | 按日期查询 | 200 + 记录列表 | ✅ 200, 返回 2 条 |

### Wallet / Pet / Shop / Inventory
| 接口 | 场景 | 期望 | 实际 |
|---|---|---|---|
| `GET /wallet` | 新用户无钱包 | 200, balance=0, 无 wallet_id | ✅ |
| `GET /wallet/transactions` | 无流水 | 200, transactions=[] | ✅ |
| `GET /pet` | 获取猫咪状态 | 200, satiety/intimacy/level 字段完整 | ✅ |
| `POST /pet/feed` | 无库存时喂食 | 400 "item not in inventory" | ✅ 400 |
| `POST /pet/play` | 无库存时玩耍 | 400 "item not in inventory" | ✅ 400 |
| `GET /shop/items` | 商品列表 | 200, 返回 food/toy/deco 3 类商品 | ✅ |
| `POST /shop/purchase` | 商品不存在 | 400/404 | ✅ 404 |
| `POST /shop/purchase` | quantity=0 | 400 | ✅ 400 |
| `POST /shop/purchase` | quantity=100 超上限 | 400 | ✅ 400 |
| `GET /inventory` | 空库存 | 200, inventory=[] | ✅ |

### Progress
| 接口 | 场景 | 期望 | 实际 |
|---|---|---|---|
| `GET /progress/streak` | 查询结构 | 200, 含 user_id/current/longest | ✅ 200 |
| `GET /progress/summary?period=week` | 当前周汇总数据正确 | 200, total_steps=5500 | ✅ 200 |

---

## Bug（3 个）

### B1 ❌ 奖励引擎静默失效 — 核心链路断裂

**级别**: 严重  
**接口**: `POST /activities` 触发 → `GET /wallet` 验证

**现象**:
- 上报 5000 步（healthkit）+ 30 分钟（healthkit）后，`saved=2` 正常写入
- 按 `reward_rules` 配置（steps rate=0.01, active_minutes rate=2.0），应获得 **50 + 60 = 110 小鱼干**
- 实际: `wallets` 表为空，`transactions` 表为空，`GET /wallet` 返回 `balance: 0`（无 wallet_id）

**根因分析**:  
`activity.Service.Upload()` 在 `inserted=true` 后同步调用 `bus.Publish(ActivityRecorded)`，`reward.Engine.onActivity()` 订阅该事件，但处理失败时只做 `log.Printf(...)` 静默丢弃，客户端和响应均无感知。DB 层面 `wallets` 表完全为空，说明 `EnsureWallet` 从未执行到——可能是 `cachedRules` 查询失败或 wallet INSERT 报错，需查服务端日志。

**影响**: 核心游戏循环（运动→小鱼干→照顾猫）完全断裂，用户无法积累货币。

---

### B2 ❌ `POST /auth/login` 接受无效 provider 枚举值

**级别**: 中  
**请求**:
```json
{"provider": "email", "provider_uid": "test@example.com"}
```

**期望**: HTTP 400（spec 定义 provider enum: [apple, google, phone]）  
**实际**: HTTP **200**，成功注册并返回 token pair

后端对 `provider` 字段仅在路由逻辑内按需处理，未做枚举范围校验，导致任意字符串均可注册账户。

---

### B3 ❌ `GET /progress/streak` 永远为 0，从不更新

**级别**: 中  
**现象**:
- 上报了 2026-07-02 和 2026-07-01 两天的活动，连续打卡应有 streak ≥ 2
- `GET /progress/streak` 始终返回 `{"current":0,"longest":0}`

**根因**: `progress.Repository.RecordActivity()` 方法（更新连续打卡）存在于代码中，但**从未被调用**。`progress.Handler.streak()` 只调用 `GetOrInitStreak`（只读/初始化），既没有订阅 `ActivityRecorded` 事件，也没有在 activity 服务层联动，streak 数据永远停留在初始值。

---

## 规范偏差（3 个）

### D1 `GET /progress/summary?period=invalid` → 200 而非 400

Spec 定义 `period` 为 enum `[week]`，传入无效值应返回 400。  
实际: 静默忽略，当作 `week` 处理（代码中 `_ = period` 已注释为 TODO）。

### D2 `GET /progress/summary?date=<非周一>` 不做对齐校验

Spec 说明 `date` 应为周一。传入周二（2026-06-30）返回 200，直接以该日期作为周起始，不纠正也不报错。建议要么拒绝非周一日期，要么自动对齐到当周周一。

### D3 `POST /activities` 去重后 records 返回 `null` 而非 `[]`

Spec 定义 `records` 字段类型为 `array`（non-nullable）。当所有记录均重复（`saved=0`）时，实际返回：
```json
{"saved": 0, "records": null}
```
应为 `"records": []`，避免客户端 null-check 遗漏。

---

## 附：测试数据快照

```
测试用户 ID : 7faecf63-eca7-403b-b4d6-a826c9a65d52
上报活动    : steps=5000 (HK) + active_minutes=30 (HK) @ 2026-07-02
              steps=500 (manual) @ 2026-07-01
期望鱼干    : 50 + 60 = 110（实际: 0 — B1）
周汇总      : total_steps=5500, active_minutes=30, days_active=2 ✅
连续打卡    : current=0, longest=0（实际应 ≥ 2 — B3）
商品目录    : cat_food_basic(10鱼), toy_ball(25鱼), deco_bow(50鱼) ✅
```
