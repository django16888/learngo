# learngo

基于 Go 语言 + JWT（JSON Web Token）的鉴权（Authentication）和授权（Authorization）示例项目。

## 功能说明

- `POST /login`：用户名密码登录，签发 JWT
- JWT 鉴权中间件：校验 Bearer Token，有效后写入请求上下文
- 角色授权中间件：仅允许具备指定角色的用户访问
- `GET /me`：仅登录用户可访问
- `GET /admin`：仅 `admin` 角色可访问

## 快速启动

```bash
go run .
```

服务默认监听 `:8080`，可通过环境变量设置 JWT 密钥：

```bash
JWT_SECRET="your-very-strong-secret" go run .
```

## 演示账号

- 普通用户：`alice / alice123`
- 管理员：`admin / admin123`

## 调用示例

1. 登录获取 token：

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"alice123"}'
```

2. 访问鉴权接口 `/me`：

```bash
curl http://localhost:8080/me \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

3. 访问管理员接口 `/admin`（需要 admin token）：

```bash
curl http://localhost:8080/admin \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

## 运行测试

```bash
go test ./...
```
