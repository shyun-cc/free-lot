---
title: API 使用手册
---

# API 使用手册

除 `GET /health` 外，请求须携带 `Authorization: Bearer <token>`。发送 JSON 时设置 `Content-Type: application/json`。时间使用含时区的 RFC 3339 格式，例如 `2026-01-01T08:00:00+08:00`。API 返回的金额是对应币种的整数最小货币单位，电量单位为整数 Wh。

## 访问范围

| 凭据 | 可调用的接口 |
| --- | --- |
| 管理员 | 所有已启用接口，包括新增、列出、修改和删除车场 |
| `operator` | 授权车场的详情、基础档案、停车会话、充电策略和报表 |
| `gate` | 授权车场的道闸入场、出口报价、出口确认和停车会话 |
| `charging` | 向授权车场提交已结算订单 |
| `reporter` | 授权车场的汇总报表 |
| `owner` | 车主本人在凭据指定车场的账单、月卡和演示缴费 |

凭据在部署时配置，见[部署指南](deployment.md)。缺少有效凭据返回 HTTP 401，超出权限范围返回 403。资源不存在或属于另一个车场时，按当前车场查询会返回 404。业务状态冲突返回 409。

API 错误响应返回 `error` 和 `traceId`。数据库不可用时，`GET /health` 返回 HTTP 503，响应含 `status: "unavailable"` 和 `traceId`。可用 `traceId` 查询服务器日志中相同的 `id`。响应头 `Trace-ID` 也提供该值。

## 车场与档案

管理员用 `POST /api/v1/lots` 创建车场，提交 `code`、`name`、IANA 时区 `timeZone` 及可选的三字母 `currency`。币种默认 `CNY`，创建后固定。`GET /api/v1/lots` 列出车场，`GET /api/v1/lots/{lotId}` 查询详情。管理员也可在详情路径用 `PUT` 更新车场或用 `DELETE` 删除空车场。

以下路径均加前缀 `/api/v1/lots/{lotId}`。集合支持 `GET` 列表和 `POST` 新增，详情在路径末尾加 `/{id}`，支持 `GET`。费率版本通过新增版本调整，其余档案详情也支持 `PUT` 和 `DELETE`。删除有引用的档案会返回 409。

| 路径 | 提交字段 |
| --- | --- |
| `/buildings` | `code`、`name` |
| `/units` | `buildingId`、`code` |
| `/occupants` | `unitId`、`kind`（`resident` 或 `merchant`）、`name` |
| `/vehicles` | `occupantId`、`plate` |
| `/spaces` | `code` |
| `/space-bindings` | `vehicleId`、`spaceId`、`validFrom`、`validUntil` |
| `/lanes` | `code`、`direction`（`entry`、`exit` 或 `bidirectional`） |
| `/tariff-versions` | `effectiveFrom`、`freeMinutes`、`stepMinutes`、`stepPriceMinor` |
| `/monthly-passes` | `plate`、`validFrom`、`validUntil` |

绑定和月卡在 `validFrom` 时生效，在 `validUntil` 时失效。同一车场的车辆或车位在同一时刻只能有一笔车位绑定。系统用入场事件时间判断绑定和月卡，并锁定当时最近生效的费率版本。入场时月卡有效的会话免停车费。

## 停车进出

在创建车道和已生效费率后，用道闸适配器凭据发起以下请求。路径均加前缀 `/api/v1/lots/{lotId}`。

1. `POST /gate/entries` 提交 `eventId`、`laneId`、`plate` 和实际入场时间 `occurredAt`。在原车场与车道重试相同事件时使用同一个 `eventId`，接口会返回原会话。用 `GET /sessions/{id}` 查询会话。
2. `POST /gate/exit-quotes` 提交出口 `laneId`，并通过 `sessionId` 或 `plate` 指定会话。报价包含 `id`、`grossMinor`、`discountMinor`、`dueMinor` 和 `expiresAt`。报价有效期为五分钟。停车分钟和计价步长均向上取整，先扣免费分钟和可用的充电折抵分钟，再计算步长。
3. 核实已收到应收金额后，用 `POST /gate/exit-confirmations` 提交 `quoteId` 和等于 `dueMinor` 的 `receivedMinor`，免费时明确传 `0`。响应为 `release: true` 时，车道适配器可发出放行指令，并按 `quoteId` 去重。接口重试会返回原确认结果。若报价过期或优惠变化，请重新报价。

确认接口由可信适配器提交实收金额。款项收取和道闸指令由接入方完成。

## 充电优惠

实例启动时设置 `FREE_LOT_CHARGING_ENABLED=true`，再为车场配置优惠。以下路径加前缀 `/api/v1/lots/{lotId}`。

- `GET /charging/policy` 查看车场策略，`PUT /charging/policy` 设置 `enabled`、正整数 `minimumWh` 和 `discountMinutes`。
- `POST /charging/settled-orders` 提交 `sourceOrderId`、`plate`、`energyWh`、`startedAt`、`finishedAt`。适配器须先确认结算、匹配车场，并为每笔订单提供全系统唯一的来源标识。重试时复用原标识和数据。

报价会检查已接入的订单。订单须达到门槛，且与同车场、同车牌的一笔停车会话存在正时长重叠。若一笔订单跨越多笔停车会话，则不发放优惠。每笔订单、每次停车均限核销一次，确认出口放行时核销。月卡已免停车费的会话无须消耗充电订单。

## 汇总报表

请求 `GET /api/v1/reports/summary?from=<RFC3339>&until=<RFC3339>`。统计窗口包含 `from` 且不包含 `until`。可重复追加 `lotId` 参数筛选指定车场；省略时返回凭据可访问的全部车场。传入未授权的车场会返回 403。

报表按车辆实际入场和确认出口的时间分别统计进、出车流。金额使用已确认的报价，按车场列出优惠前费额 `grossMinor`、减免 `discountMinor`、优惠后应收 `receivableMinor` 和实收 `receivedMinor`。跨车场金额按币种分别汇总。


## 网页查询接口

管理员、`operator` 和 `owner` 可调用 `GET /api/v1/access/me` 查看凭据角色与授权车场。

- 管理员和 `operator` 在车场路径下用 `GET /sessions` 查在场车辆，用 `GET /gate/events` 查入场和已确认出场记录。可传 `plate` 精确匹配以及从 1 开始的 `page`。响应包含 `items` 和 `hasMore`，每页最多 50 条。
- 车主在车场路径下用 `GET /owner/parking` 查看自己的在场账单。无在场车辆时返回 JSON `null`。`GET /owner/monthly-passes` 查看本车牌月卡。
- 实例启用演示缴费时，车主可向 `POST /owner/demo-payment` 提交该账单的 `sessionId`、`quotedAt`、`grossMinor`、`dueMinor`、`chargingMinutes` 与 `chargingWh`。确认成功后返回 `status: "simulated"` 与 `confirmedAt`。报价过期或金额变化时请刷新账单。实际收费结场由可信出口适配器处理。
