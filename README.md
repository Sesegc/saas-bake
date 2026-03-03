# saas-bake（前后端分离后台管理系统）

## 本次修复重点：接口 404 原因与更正
你本地出现 404 的常见原因是**请求前缀不一致**（只用 `/api/v1/...` 或只用 `/api/...`）。
本次后端已同时兼容：
- `/api/v1/*`
- `/api/*`

并新增 NoRoute 友好提示，返回可用前缀和示例登录地址，方便定位问题。

## 当前能力
- 登录鉴权：`POST /api/v1/auth/login`（或 `/api/auth/login`）
- 后台页面：看板、收银、商品、会员、门店、财务、库存
- 继续开发功能：
  - 商品新增
  - 会员新增
  - 门店新增
  - 库存调整（补货）
  - 财务对账列表

## 快速启动
### 后端
```bash
cd server
go mod tidy
go run ./cmd
```

### 前端
```bash
cd web
npm install
npm run dev
```

访问：`http://127.0.0.1:5173`

## 测试账号
- owner / 123456
- manager / 123456
- cashier / 123456
