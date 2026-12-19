# 木兰低空平台 V4 后端（Go / Simple Admin v1.9.0 分布式微服务版）

基于 **Simple Admin v1.9.0（go-zero 1.11 + Ent 0.14 + gRPC + Casbin v3）** 构建的木兰低空无人机综合管理平台分布式微服务后端，采用 **PostgreSQL 16 + PostGIS 3.4** 空间数据库，完整复用 Simple Admin 的分布式认证（JWT + Redis 黑名单）、Casbin RBAC 权限、多租户/部门/菜单/字典与定时任务/消息中心生态。

---

## 微服务拓扑

| 服务 | 入口 | 默认端口 | 职责 | 状态 |
| :--- | :--- | :--- | :--- | :--- |
| **`core-rpc`** | `rpc/core.go` | `9101` (gRPC) | 底座核心 RPC：用户、角色、部门、菜单、字典、API 权限、Token | 已就绪 |
| **`core-api`** | `api/core.go` | `9100` (HTTP) | 底座核心网关：登录认证、验证码、系统管理 HTTP 接口 | 已就绪 |
| **`mulan-api`** | `mulan/api/mulan.go` | `9200` (HTTP) | 木兰低空业务微服务：资源台账（已完成）、空域围栏、任务工单、物联接入 | `asset` 范本已完成 |

> 后续高并发模块（如 `mulan-iot` 遥测削峰、大疆上云长连接）可直接按 `go-zero` 规范拆分为独立 `mulan/iot-rpc` 服务，由 `mulan-api` 通过 gRPC 调用并支持 K8s / Etcd 服务发现。

---

## 技术栈

- **运行时**：Go 1.27+
- **微服务框架**：go-zero 1.11 · gRPC · Etcd / Kubernetes 服务发现 · OpenTelemetry · Prometheus
- **数据与空间引擎**：PostgreSQL 16 + PostGIS 3.4（底座表走 Ent，空间业务表走参数化 PostGIS SQL）
- **鉴权与中间件**：JWT + Redis + Casbin v3（`mulan-api` 直接复用 `AuthorityMiddleware`）· EMQX 5.x · ZLMediaKit · MinIO / S3

详细功能与接口开发清单见：[docs/MULAN_API_DESIGN.md](docs/MULAN_API_DESIGN.md)  
配套前端仓库：[mulan-frontend-simple-admin](https://github.com/Jokerboozp/mulan-frontend-simple-admin)（Simple Admin Vben5 UI v1.9.0 / Vue 3 + Vben Admin 5）

---

## 快速开始

### 1. 启动基础设施（PostGIS + Redis + EMQX）

```powershell
docker compose -f deploy/docker-compose-postgis.yaml up -d
```

> 容器启动时会自动导入 `sql/mulan_postgis_schema.sql` 初始化 PostGIS 扩展与 18 张业务表。

### 2. 静态检查、单元测试与编译全部微服务

```powershell
go vet ./mulan/...
go test -v ./mulan/...
go build ./api
go build ./rpc
go build ./mulan/api
```

### 3. 本地启动服务（三个终端）

```powershell
# 1. 启动核心 RPC 服务 (9101)
go run ./rpc/core.go -f rpc/etc/core.yaml

# 2. 启动核心 HTTP 网关 (9100)
go run ./api/core.go -f api/etc/core.yaml

# 3. 启动木兰低空业务微服务 (9200)
go run ./mulan/api/mulan.go -f mulan/api/etc/mulan.yaml
```

---

## 致谢

本项目基于开源项目 [Simple Admin v1.9.0](https://github.com/suyuan32/simple-admin-core/releases/tag/v1.9.0) 二次开发，遵循原项目开源协议（见 [LICENSE](LICENSE)）。
