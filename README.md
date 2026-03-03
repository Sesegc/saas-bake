# saas-bake（前后端分离）

这是一个按烘焙 SaaS PRD 初始化的 **前后端分离** 项目：

- `server/`：后端 API（Go + Gin）
- `web/`：前端管理台（Vue3 + Vite + Element Plus）
- `sql/`：数据库初始化脚本
- `deploy/`：本地依赖（MySQL / Redis）

## 目录结构

```text
.
├── deploy/
│   └── docker-compose.yml
├── docs/
│   └── 烘焙SaaS-PRD-gin-vue-admin.md
├── server/
│   ├── cmd/main.go
│   └── internal/
│       ├── bootstrap/
│       ├── config/
│       ├── modules/
│       ├── router/
│       └── store/
├── sql/
│   └── 001_init_schema.sql
└── web/
    ├── package.json
    ├── vite.config.js
    └── src/
```

## 一、启动后端（API）

```bash
cd server
go mod tidy
go run ./cmd
```

默认地址：`http://127.0.0.1:8080`

- 健康检查：`GET /healthz`
- 收款接口：
  - `POST /api/v1/cashier/orders`
  - `GET /api/v1/cashier/orders`
  - `POST /api/v1/cashier/orders/:orderNo/refund`

## 二、启动前端（Web）

```bash
cd web
npm install
npm run dev
```

默认地址：`http://127.0.0.1:5173`

前端通过 Vite 代理 `/api` 到后端 `8080`，避免开发期跨域问题；
后端也开启了可配置 CORS（`ALLOW_CORS=true`）用于直接跨域访问。

## 三、启动数据库依赖（可选）

```bash
cd deploy
docker compose up -d
```

- MySQL: `3306`
- Redis: `6379`

## 现状说明

- 已实现：前后端分离骨架 + P0 收款演示闭环（创建/列表/退款）。
- 待实现：接入 GVA 的鉴权与数据权限、MySQL 持久化、更多业务模块页面。
