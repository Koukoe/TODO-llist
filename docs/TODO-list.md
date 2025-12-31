---
title: TODO-list
language_tabs:
  - shell: Shell
  - http: HTTP
  - javascript: JavaScript
  - ruby: Ruby
  - python: Python
  - php: PHP
  - java: Java
  - go: Go
toc_footers: []
includes: []
search: true
code_clipboard: true
highlight_theme: darkula
headingLevel: 2
generator: "@tarslib/widdershins v4.0.30"

---

# TODO-list

Base URLs:

# Authentication

# 用户模块

## POST register

POST /api/v1/users/register

> Body 请求参数

```json
{
  "username": "uSeRnAmE",
  "password": "123456"
}
```

### 请求参数

| 名称       | 位置 | 类型   | 必选 | 说明   |
| ---------- | ---- | ------ | ---- | ------ |
| body       | body | object | 是   | none   |
| » username | body | string | 是   | 用户名 |
| » password | body | string | 是   | 密码   |

> 返回示例

> 200 Response

```json
{
  "msg": "注册成功",
  "status": 200
}
```

> 400 Response

```json
{
  "msg": "用户名已存在",
  "status": 400
}
```

### 返回结果

| 状态码 | 状态码含义                                                       | 说明 | 数据模型 |
| ------ | ---------------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)          | none | Inline   |
| 400    | [Bad Request](https://tools.ietf.org/html/rfc7231#section-6.5.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

状态码 **400**

| 名称    | 类型   | 必选 | 约束 | 中文名 | 说明 |
| ------- | ------ | ---- | ---- | ------ | ---- |
| » error | string | true | none |        | none |

## POST login

POST /api/v1/users/login

> Body 请求参数

```json
{
  "username": "uSeRnAmE",
  "password": "123456"
}
```

### 请求参数

| 名称       | 位置 | 类型   | 必选 | 说明   |
| ---------- | ---- | ------ | ---- | ------ |
| body       | body | object | 是   | none   |
| » username | body | string | 是   | 用户名 |
| » password | body | string | 是   | 密码   |

> 返回示例

> 200 Response

```json
{
  "data": {
    "token": "string"
  },
  "msg": "string",
  "status": 0
}
```

```json
{
  "msg": "密码错误",
  "status": 401
}
```

```json
{
  "msg": "用户不存在",
  "status": 401
}
```

### 返回结果

| 状态码 | 状态码含义                                                      | 说明 | 数据模型 |
| ------ | --------------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)         | none | Inline   |
| 401    | [Unauthorized](https://tools.ietf.org/html/rfc7235#section-3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » data   | object  | true | none |        | none |
| »» token | string  | true | none |        | none |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

状态码 **401**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

# 事务模块

## POST 增

POST /api/v1/tasks

> Body 请求参数

```json
{
  "title": "标题1",
  "content": "内容1",
  "start_time": 1703800000000,
  "end_time": 1704000000000
}
```

### 请求参数

| 名称          | 位置   | 类型    | 必选 | 说明 |
| ------------- | ------ | ------- | ---- | ---- |
| Authorization | header | string  | 是   | none |
| body          | body   | object  | 是   | none |
| » title       | body   | string  | 是   | none |
| » content     | body   | string  | 是   | none |
| » start_time  | body   | integer | 是   | none |
| » end_time    | body   | integer | 是   | none |

> 返回示例

> 200 Response

```json
{
  "data": {
    "id": 10,
    "title": "标题1",
    "content": "内容1",
    "status": 0,
    "start_time": 1703800000000,
    "end_time": 1704000000000,
    "created_at": "2025-12-31T11:49:03.175+08:00",
    "updated_at": "2025-12-31T11:49:03.175+08:00"
  },
  "msg": "任务创建成功",
  "status": 200
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称          | 类型    | 必选 | 约束 | 中文名 | 说明 |
| ------------- | ------- | ---- | ---- | ------ | ---- |
| » data        | object  | true | none |        | none |
| »» id         | integer | true | none |        | none |
| »» title      | string  | true | none |        | none |
| »» content    | string  | true | none |        | none |
| »» status     | integer | true | none |        | none |
| »» start_time | integer | true | none |        | none |
| »» end_time   | integer | true | none |        | none |
| »» created_at | string  | true | none |        | none |
| »» updated_at | string  | true | none |        | none |
| » msg         | string  | true | none |        | none |
| » status      | integer | true | none |        | none |

## GET 查

GET /api/v1/tasks

### 请求参数

| 名称          | 位置   | 类型   | 必选 | 说明                       |
| ------------- | ------ | ------ | ---- | -------------------------- |
| status        | query  | string | 否   | all / todo / done, 默认all |
| q             | query  | string | 否   | 关键词                     |
| page          | query  | string | 否   | 页码, 默认1                |
| page_size     | query  | string | 否   | 页大小, 默认10, 最大50     |
| Authorization | header | string | 是   | none                       |

> 返回示例

> 200 Response

```json
{
  "status": 200,
  "msg": "任务列表获取成功",
  "data": {
    "tasks": [
      {
        "id": 11,
        "title": "标题2",
        "content": "内容2",
        "status": 0,
        "start_time": 1703800000000,
        "end_time": 1704000000000,
        "created_at": "2025-12-31T11:52:46.739+08:00",
        "updated_at": "2025-12-31T11:52:46.739+08:00"
      },
      {
        "id": 10,
        "title": "标题1",
        "content": "内容1",
        "status": 1,
        "start_time": 1703800000000,
        "end_time": 1704000000000,
        "created_at": "2025-12-31T11:49:03.175+08:00",
        "updated_at": "2025-12-31T11:51:51.48+08:00"
      }
    ],
    "total": 2,
    "page": 1,
    "page_size": 10,
    "total_page": 1
  }
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称           | 类型     | 必选 | 约束 | 中文名 | 说明 |
| -------------- | -------- | ---- | ---- | ------ | ---- |
| » status       | integer  | true | none |        | none |
| » msg          | string   | true | none |        | none |
| » data         | object   | true | none |        | none |
| »» tasks       | [object] | true | none |        | none |
| »»» id         | integer  | true | none |        | none |
| »»» title      | string   | true | none |        | none |
| »»» content    | string   | true | none |        | none |
| »»» status     | integer  | true | none |        | none |
| »»» start_time | integer  | true | none |        | none |
| »»» end_time   | integer  | true | none |        | none |
| »»» created_at | string   | true | none |        | none |
| »»» updated_at | string   | true | none |        | none |
| »» total       | integer  | true | none |        | none |
| »» page        | integer  | true | none |        | none |
| »» page_size   | integer  | true | none |        | none |
| »» total_page  | integer  | true | none |        | none |

## DELETE 删（批量）

DELETE /api/v1/tasks

### 请求参数

| 名称          | 位置   | 类型   | 必选 | 说明              |
| ------------- | ------ | ------ | ---- | ----------------- |
| scope         | query  | string | 否   | all / todo / done |
| Authorization | header | string | 是   | none              |

> 返回示例

> 200 Response

```json
{
  "data": {
    "deleted_count": 1
  },
  "msg": "任务批量删除成功",
  "status": 200
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称             | 类型    | 必选 | 约束 | 中文名 | 说明 |
| ---------------- | ------- | ---- | ---- | ------ | ---- |
| » data           | object  | true | none |        | none |
| »» deleted_count | integer | true | none |        | none |
| » msg            | string  | true | none |        | none |
| » status         | integer | true | none |        | none |

## PATCH 改（单个）

PATCH /api/v1/tasks/{id}/status

> Body 请求参数

```json
{
  "status": 1
}
```

### 请求参数

| 名称          | 位置   | 类型    | 必选 | 说明            |
| ------------- | ------ | ------- | ---- | --------------- |
| id            | path   | string  | 是   | 任务id          |
| Authorization | header | string  | 是   | none            |
| body          | body   | object  | 是   | none            |
| » status      | body   | integer | 是   | 0未完成 1已完成 |

> 返回示例

> 200 Response

```json
{
  "msg": "任务状态更新成功",
  "status": 200
}
```

> 500 Response

```json
{
  "msg": "更新任务状态失败: 任务未找到或无权限",
  "status": 500
}
```

### 返回结果

| 状态码 | 状态码含义                                                                 | 说明 | 数据模型 |
| ------ | -------------------------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)                    | none | Inline   |
| 500    | [Internal Server Error](https://tools.ietf.org/html/rfc7231#section-6.6.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

状态码 **500**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

## PATCH 改（批量）

PATCH /api/v1/tasks/status

> Body 请求参数

```json
{
  "scope": "all",
  "status": 1
}
```

### 请求参数

| 名称          | 位置   | 类型    | 必选 | 说明              |
| ------------- | ------ | ------- | ---- | ----------------- |
| Authorization | header | string  | 是   | none              |
| body          | body   | object  | 是   | none              |
| » scope       | body   | string  | 是   | all / todo / done |
| » status      | body   | integer | 是   | 0未完成 1已完成   |

> 返回示例

> 200 Response

```json
{
  "data": {
    "updated_count": 1
  },
  "msg": "任务状态批量更新成功",
  "status": 200
}
```

### 返回结果

| 状态码 | 状态码含义                                              | 说明 | 数据模型 |
| ------ | ------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称             | 类型    | 必选 | 约束 | 中文名 | 说明 |
| ---------------- | ------- | ---- | ---- | ------ | ---- |
| » data           | object  | true | none |        | none |
| »» updated_count | integer | true | none |        | none |
| » msg            | string  | true | none |        | none |
| » status         | integer | true | none |        | none |

## DELETE 删（单个）

DELETE /api/v1/tasks/{id}

### 请求参数

| 名称          | 位置   | 类型   | 必选 | 说明   |
| ------------- | ------ | ------ | ---- | ------ |
| id            | path   | string | 是   | 任务id |
| Authorization | header | string | 是   | none   |

> 返回示例

> 200 Response

```json
{
  "msg": "任务删除成功",
  "status": 200
}
```

> 500 Response

```json
{
  "msg": "删除任务失败: 任务未找到或无权限",
  "status": 500
}
```

### 返回结果

| 状态码 | 状态码含义                                                                 | 说明 | 数据模型 |
| ------ | -------------------------------------------------------------------------- | ---- | -------- |
| 200    | [OK](https://tools.ietf.org/html/rfc7231#section-6.3.1)                    | none | Inline   |
| 500    | [Internal Server Error](https://tools.ietf.org/html/rfc7231#section-6.6.1) | none | Inline   |

### 返回数据结构

状态码 **200**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

状态码 **500**

| 名称     | 类型    | 必选 | 约束 | 中文名 | 说明 |
| -------- | ------- | ---- | ---- | ------ | ---- |
| » msg    | string  | true | none |        | none |
| » status | integer | true | none |        | none |

# 数据模型

