# API 文档

## 接口列表

### 获取用户信息

**请求地址：** `GET /api/users/{id}`

**参数：**

- `id` - 用户ID
- `include` - 可选，关联数据

**响应示例：**

```json
{
  "id": 1,
  "name": "张三",
  "email": "zhangsan@example.com",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 创建用户

**请求地址：** `POST /api/users`

**请求体：**

```json
{
  "name": "李四",
  "email": "lisi@example.com"
}
```

---

## 错误码

| 错误码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 注意事项

> 所有接口都需要在请求头中携带 `Authorization: Bearer <token>`
