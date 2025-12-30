# TODO-list 备忘录项目

基于 Gin + GORM + MySQL + JWT 的待办事项管理 API

## 项目结构
```text
.
├── api/            # Handler 层（处理 HTTP 请求）
├── service/        # Service 层（业务逻辑）
├── internal/
│ ├── dao/          # DAO 层（数据库操作）
│ └── model/        # 数据模型
├── middleware/     # 中间件（JWT 鉴权）
├── router/         # 路由注册
├── conf/           # 配置文件及加载
├── pkg/
│ ├── database/     # 数据库初始化
│ ├── jwt/          # JWT 工具
│ └── util/         # 工具函数
├── docs/           # apifox生成的接口文档
├── main.go
└── README.md
```

## 待优化

- 现在的返回写得有点丑，我要找时间改好看一点