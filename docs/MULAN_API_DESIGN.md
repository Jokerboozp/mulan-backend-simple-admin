# 木兰低空平台 V4（Simple Admin v1.9.0 / go-zero 分布式微服务 + PostGIS）后端接口与模块实现清单

> **基线环境**：Go 1.27 (`windows/amd64`) · Simple Admin v1.9.0 · go-zero 1.11 · Ent 0.14 · Casbin v3 · PostgreSQL 16 + PostGIS 3.4  
> **数据模型**：[`sql/mulan_postgis_schema.sql`](../sql/mulan_postgis_schema.sql)  
> **微服务配置**：[`mulan/api/etc/mulan.yaml`](../mulan/api/etc/mulan.yaml)（与 `api/etc/core.yaml` 共享 JWT `AccessSecret`、Redis 与 Casbin 策略库）  
> **范本模块**：`mulan/api/internal/asset`（已完成 6 大资源 CRUD + PostGIS 空间查询 + go-zero 路由 + JWT/Casbin 鉴权 + 单元测试）

---

## 通用规范约定

1. **分布式微服务架构**：
   * `core-rpc`（`9101`）与 `core-api`（`9100`）负责认证、用户、角色、部门、菜单、字典、API 权限管理。
   * `mulan-api`（`9200`）作为独立的木兰低空业务微服务，所有管理接口统一挂载在 **`/mulan/...`** 前缀下，并通过 `rest.WithJwt` + [`AuthorityMiddleware`](../mulan/api/internal/middleware/authority_middleware.go) 自动接入 Simple Admin 分布式 JWT 黑名单与 Casbin RBAC 权限校验。
   * **后续横向拆分建议**：当 `mulan-iot`（遥测削峰/大疆长连接/ZLM Hook）或 `mulan-airspace` 需要独立扩缩容时，可用 `goctls` 在 `mulan/` 下新增 `iot-rpc` / `airspace-rpc` gRPC 服务，由 `mulan-api` 通过 `zrpc` 调用（支持 K8s / Etcd 服务发现）。
2. **PostGIS 空间字段读写范式**：
   * 底座系统表走 Simple Admin 原生 **Ent ORM**；木兰低空空间业务表与 PostgreSQL 原生月度分区表使用 `*sql.DB`（`lib/pq`）执行 `$1, $2...` 参数化原生 PostGIS SQL（参考 [`mulan/api/internal/asset/repo.go`](../mulan/api/internal/asset/repo.go)）。
3. **统一响应与操作人上下文**：
   * 使用 [`kit.ExtractOperator(r.Context())`](../mulan/api/internal/kit/http.go) 从 JWT Claims 提取 `UserID / TenantID / DeptID`。
   * 响应格式统一为 `{ "code": 0, "msg": "success", "data": ... }`，与 Simple Admin Vben5 前端拦截器对齐。
   * EMQX Webhook、ZLM Hook、遥控器激活与司空 ISV 回调不经过 JWT 中间件，必须独立实现**强密钥/签名校验 + 默认拒绝（fail-closed）**。
4. **本地编译与测试门禁**：
   ```powershell
   go vet ./mulan/...
   go test -v ./mulan/...
   go build -o NUL ./api
   go build -o NUL ./rpc
   go build -o NUL ./mulan/api
   ```

---

## 一、`mulan/asset`（低空资源台账 — 已完成范本）

> 路由前缀：`/mulan/asset` · 代码目录：[`mulan/api/internal/asset/`](../mulan/api/internal/asset)

- [x] **1. 机巢台账（表 `mulan_dock`）**
  - `GET /docks`、`GET /docks/:id`、`POST /docks`、`PUT /docks/:id`、`DELETE /docks/:id`
  - `GET /docks/covering?longitude=&latitude=&dockType=`：PostGIS `ST_DWithin` 覆盖机巢检索并按球面距离升序返回
- [x] **2. 无人机台账（表 `mulan_drone`）**
  - `GET /drones`、`GET /drones/:id`、`POST /drones`、`PUT /drones/:id`、`DELETE /drones/:id`
- [x] **3. 载荷与飞手台账（表 `mulan_payload`、`mulan_pilot`）**
  - `GET /payloads`、`POST /payloads`、`DELETE /payloads/:id`
  - `GET /pilots`、`POST /pilots`、`DELETE /pilots/:id`
- [x] **4. 航线台账（表 `mulan_route`）**
  - `GET /routes`、`GET /routes/:id`、`POST /routes`、`PUT /routes/:id`、`DELETE /routes/:id`（PostGIS 自动计算航点数与总长）
  - `POST /routes/intersecting`：请求体为区域 GeoJSON，基于 PostGIS `ST_Intersects` 返回相交启用航线
- [x] **5. 空间地标与行业要素（表 `mulan_landmark`）**
  - `GET /landmarks`、`GET /landmarks/:id`、`POST /landmarks`、`PUT /landmarks/:id`、`DELETE /landmarks/:id`
  - `GET /landmarks/:id/clip-by-dock/:dockId`：基于 PostGIS `ST_Intersection` + 球面缓冲区裁剪河道/林区覆盖区域

---

## 二、`mulan/airspace`（空域与围栏监管 — 待实现）

> 路由前缀：`/mulan/airspace` · 建议目录：`mulan/api/internal/airspace/`

### 1. 空域电子围栏（表 `mulan_airspace_zone`）

- [ ] `GET /zones`、`GET /zones/:id`、`POST /zones`、`PUT /zones/:id`、`DELETE /zones/:id`
  * 校验：`zoneCode` 租户内唯一、`lowerAltM <= upperAltM`、生效时间窗 `effectiveStart < effectiveEnd`。
  * 联动：落库后异步同步大疆自定义飞行区（`DJI_BUILTIN` 不反向推送）。
- [ ] `GET /zones/viewport?minLng=&minLat=&maxLng=&maxLat=&zoneType=`：`ST_Intersects(geom, ST_MakeEnvelope(...))` 走 `GIST` 索引。
- [ ] `POST /zones/check-point`：Body `{longitude, latitude, altAslM, altRelM}`，平面 `ST_Covers` + 按 `alt_mode` 区分 `AGL`/`ASL` 比对高度区间。
- [ ] `POST /zones/check-geometry`：Body `{geomGeojson, lowerAltM, upperAltM}`，返回冲突禁飞/限飞区。
- [ ] `POST /zones/:id/sync-dji`：手动重推至大疆上云并回写 `fh_area_id / fh_sync_status / fh_sync_time`。

### 2. 空域飞行审批单（表 `mulan_airspace_approval`）

- [ ] `GET /approvals`、`GET /approvals/:id`、`POST /approvals`（初始状态强制 `PENDING`，PostGIS 存 `apply_geom`）
- [ ] `POST /approvals/:id/approve`：仅 `PENDING -> APPROVED`（条件更新防并发双审）。
- [ ] `POST /approvals/:id/reject`：必填驳回原因，仅 `PENDING -> REJECTED`。
- [ ] `POST /approvals/:id/revoke`：仅 `PENDING / APPROVED -> REVOKED`。
- [ ] `GET /approvals/task/:taskId/status`：查询任务最新审批单状态（起飞前防黑飞强校验）。

### 3. 空域越界告警（表 `mulan_airspace_alarm`）

- [ ] `GET /alarms`、`GET /alarms/:id`
- [ ] `POST /alarms/:id/handle`：标记 `handled = true`，写 `handled_by / handled_at`，防重复处置。
- [ ] 告警产生遵循：**先落库获取主键 ID → 按飞机真实 `department_id` 推送 EMQX `mulan/iot/view/dept/{deptId}/alarm`**。

### 4. 实时飞行遥测（月度分区表 `mulan_flight_telemetry`）

- [ ] `GET /telemetry/sortie/:sortieId?primaryOnly=true&dedupBySecond=true`
- [ ] `GET /telemetry/order/:orderId?primaryOnly=true&dedupBySecond=true`
- [ ] `GET /telemetry/drone/:droneCode/recent?minutes=30`（上限 180，按 `sample_time_ms >= sinceMs` 触发分区裁剪）
- [ ] 内部幂等微批写入（`ON CONFLICT ... DO NOTHING`）与每月分区自动维护任务（可接入 `simple-admin-job`）。

---

## 三、`mulan/task`（任务工单与架次 — 待实现）

> 路由前缀：`/mulan/task` · 建议目录：`mulan/api/internal/task/`

### 1. 巡检主任务（表 `mulan_task`）

- [ ] `GET /tasks`、`GET /tasks/:id`、`POST /tasks`、`PUT /tasks/:id`、`DELETE /tasks/:id`（`DRAFT` 可编辑删除，`scene_ext jsonb` 承载多场景扩展）
- [ ] `POST /tasks/:id/publish`：`DRAFT -> UNEXECUTED`；`need_airspace=true` 时联动提交空域审批。
- [ ] `POST /tasks/:id/pause`：`UNEXECUTED / EXECUTING -> PAUSED`。
- [ ] `POST /tasks/:id/resume`：有在飞实体工单回 `EXECUTING`，否则回 `UNEXECUTED`。
- [ ] `POST /tasks/:id/terminate`：收口未执行工单与在飞架次并撤回空域审批。
- [ ] `GET /tasks/:id/execution-dates`：返回日常任务实体工单去重执行日期倒序列表。

### 2. 巡检执行工单（表 `mulan_order`）

- [ ] `GET /orders`、`GET /orders/:id`
- [ ] `PUT /orders/:id/dispatch`：仅 `UNEXECUTED` 允许改派机巢/无人机/飞手/载荷/航线。
- [ ] `POST /orders/:id/start`：强校验空域审批 `APPROVED` → 创建架次 → 按需下发大疆真航线 → 推进父任务至 `EXECUTING`。
- [ ] `POST /orders/:id/complete`：`EXECUTING -> FINISHED`，收口关联架次并检查父任务终态。
- [ ] `POST /orders/:id/cancel`：置 `CANCELED` 并触发父任务终态检查。
- [ ] **定时调度任务（接入 `simple-admin-job` / Asynq）**：① 日常任务每日幂等克隆实体工单；② 固定机巢到点自动起飞。

### 3. 飞行架次（表 `mulan_order_sortie`）

- [ ] `GET /sorties`、`GET /sorties/:id`
- [ ] `POST /sorties/rc/prepare`：手飞架次准备，生成唯一 `stream_token` 与 ZLM 推流地址。
- [ ] `GET /sorties/:id/replay`：过程回放聚合（权威指标 + 轨迹 + 关联告警 + 媒体列表 + 双源误差摘要）。

### 4. 巡检业务告警（表 `mulan_inspection_alarm`）

- [ ] `GET /alarms`、`GET /alarms/:id`、`POST /alarms`（人工录入先落库再推 EMQX）
- [ ] `POST /alarms/:id/handle`：写处置记录与处置人。
- [ ] `GET /alarms/stats`：按时间/部门/类别统计告警总量与处置率。

### 5. 巡检媒体与报告（表 `mulan_media_asset`、`mulan_task_report`）

- [ ] `GET /media`、`GET /media/:id`、`DELETE /media/:id`、`GET /media/:id/preview-url`（S3 预签名 / 大疆云端签名 URL）
- [ ] `GET /reports`、`GET /reports/:id`、`DELETE /reports/:id`、`POST /reports/generate`

---

## 四、`mulan/iot`（物联接入与流媒体 — 待实现，建议高并发时拆为独立 `mulan/iot-rpc`）

> 路由前缀：`/mulan/iot` · 建议目录：`mulan/api/internal/iot/`

### 1. Web 实时态势接入（需 JWT + Casbin）

- [ ] `GET /realtime/grant`：签发 10 分钟短期 EMQX `username/password` 写入 Redis，返回 `wsUrl` 与授权 Topic 列表。
- [ ] `GET /realtime/snapshot`：返回 `highWaterRev` + 部门权限内近 30 秒在线无人机快照。
- [ ] `GET /realtime/gap-fill?droneCode=&fromRev=`：从 Redis 300 点环形列表返回增量帧。

### 2. EMQX 5.x AuthN / AuthZ Webhook（无登录态，默认 `deny`）

- [ ] `POST /emqx/authn`：校验服务账号、`web_*` Redis 短期凭证、`rc_*` 遥控器 SHA-256 哈希密钥。
- [ ] `POST /emqx/authz`：Web 端禁 `publish`，仅允许订阅授权部门/工单/个人收件箱；遥控器仅允许自身 `rcSn` 前缀。

### 3. 遥控器凭证与弱网补传（表 `mulan_rc_credential`）

- [ ] `GET /rc`、`GET /rc/:id`、`POST /rc`、`PUT /rc/:id`、`DELETE /rc/:id`（库内仅存 SHA-256 哈希）
- [ ] `POST /rc/activate`（无登录态，校验 `rcSn + deviceSecret`）
- [ ] `POST /rc/telemetry/batch`（无登录态，校验遥控器密钥，弱网批量补传）

### 4. 大疆上云 API 2 网关与远程控制（表 `mulan_device_command_log`）

- [ ] `POST /dji/isv-auth/webhook`（无登录态，校验大疆签名，15 分钟短期影子令牌）
- [ ] `POST /dji/devices/sync`、`POST /dji/waylines/upload-geojson`
- [ ] `POST /dji/control/flight`、`POST /dji/control/payload`、`POST /dji/maintain/dock-cmd`
- [ ] `GET /dji/maintain/hms/:deviceSn`、`GET /dji/maintain/firmware/:deviceSn`、`POST /dji/maintain/firmware/upgrade`
- [ ] `POST /dji/maintain/logs/upload`、`GET /dji/maintain/logs/:deviceSn`
- [ ] `POST /dji/mapping/create`、`GET /dji/mapping/:taskId`

### 5. ZLMediaKit 流媒体 Hook（无登录态，强制校验 `X-ZLM-Hook-Secret`）

- [ ] `POST /zlm/hooks/on-publish`：校验密钥；`dock_*` 旁路流放行不录像；手飞流校验 `streamToken` 并返回整型 `code=0` 与 300s 切片录像配置。
- [ ] `POST /zlm/hooks/on-stream-changed`：按需调用洪瑞 AI `add_stream / remove_stream`，断流回写 `publish_end_time`。
- [ ] `POST /zlm/hooks/on-record-mp4`：异步流式转存 S3/MinIO、幂等写 `mulan_media_asset` 并清理本地盘。

### 6. 后台常驻消费管线（Go Goroutine + Graceful Shutdown）

- [ ] **大疆源头 EMQX 只读订阅 + 通知中心 WS**：Redis 分布式锁选 Active Leader 单例。
- [ ] **EMQX 长连接异步发布器**：`paho.mqtt.golang` 长连接替代高频 HTTP publish。
- [ ] **遥测异步削峰与双源比对管线**：有界 `chan` + Worker Goroutine + 离地门禁 + `1s / 200` 条微批 + 优雅刷盘 + Redis Pipeline 写快照/300 点环 + 5 秒滑窗插值比对。
