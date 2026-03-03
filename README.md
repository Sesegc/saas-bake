# saas-bake（前后端分离后台管理系统）

这是一个按烘焙 SaaS PRD 持续迭代的 **后台管理系统**：

- `server/`：后端 API（Go + Gin）
- `web/`：后台管理端（Vue3 + Vite + Element Plus + Vue Router）
- `sql/`：数据库初始化脚本
- `deploy/`：本地依赖（MySQL / Redis）

## 已实现（当前阶段）

### 1) 后台登录与鉴权
- 登录接口：`POST /api/v1/auth/login`
- Token 鉴权中间件：除 `/healthz` 和 `/auth/login` 外，其他 API 需登录后访问
- 内置测试账号：
  - `owner / 123456`
  - `manager / 123456`
  - `cashier / 123456`

### 2) 后台管理系统框架（不是单页演示）
- 左侧菜单 + 顶部栏 + 路由页面
- 页面模块：经营看板、收银管理、商品管理、会员管理、财务管理、库存预警

### 3) 后端功能（持续开发中）
- 收银：创建订单、订单列表、退款
- 财务：日结概览、对账列表（演示数据）
- 商品：商品列表、商品新增
- 会员：会员列表、召回列表
- 库存：预警列表
- BI：老板看板

## 快速启动

### 启动后端
```bash
cd server
go mod tidy
go run ./cmd
```

### 启动前端后台
```bash
cd web
npm install
npm run dev
```

访问：`http://127.0.0.1:5173`

### 启动依赖（可选）
```bash
cd deploy
docker compose up -d
```

## 说明
当前版本已经是“后台管理系统形态 + 登录 + 多模块页面”，并在此基础上继续推进后续功能。
