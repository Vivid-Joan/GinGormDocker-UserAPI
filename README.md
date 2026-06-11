# GinGormDocker-UserAPI

> User management API built with Gin & GORM, fully containerized with Docker

基于 Gin Web 框架和 GORM ORM 构建的用户管理 RESTful API 服务。该项目采用 Docker 容器化部署，通过 Docker Compose 一键启动应用及 MySQL 数据库依赖。

Gin Framework
GORM
Docker
Go

## 🚀 项目简介

这是一个简单的用户信息增删改查（CRUD）服务，主要特性包括：

- **Gin Web Framework**: 高性能 HTTP 框架，用于处理路由和请求。
- **GORM**: 强大的 ORM 库，用于操作 MySQL 数据库。
- **Docker Compose**: 一键编排应用和数据库环境。
- **环境变量配置**: 数据库连接信息通过环境变量注入，便于配置。

## 🛠️ 环境准备

在运行项目之前，请确保您的服务器已安装以下环境：

- [Docker](https://www.docker.com/get-started) (v20.10.0+)
- [Docker Compose](https://docs.docker.com/compose/) (v2.0.0+)

## 📦 快速启动

推荐使用 `docker-compose` 方式一键部署，无需手动配置 Go 环境。

### 1. 克隆代码

```bash
git clone https://github.com/Vivid-Joan/GinGormDocker-UserAPI.git
cd GinGormDocker-UserAPI
```

### 2. 启动服务

执行以下命令构建镜像并启动容器：

```bash
docker compose up --build -d
```

### 3. 验证运行

- **应用端口**: 8080
- **数据库端口**: 3306 (映射到宿主机，容器内为 3306)
- **访问健康检查接口**：`http://localhost:8080/users` 
  > 注意: 根据日志显示，数据库初始化可能需要 10-20 秒。如果应用启动时报错 connection refused，请稍等片刻让 MySQL 完全启动，或者重启应用容器。

## **🗃️ 数据库配置**

本项目使用 MySQL 8.0。相关配置定义在 `docker-compose.yml` 中，您也可以通过修改该文件自定义以下参数：


| 环境变量                  | 默认值         | 说明            |
| --------------------- | ----------- | ------------- |
| `MYSQL_ROOT_PASSWORD` | `root`      | 数据库 root 用户密码 |
| `MYSQL_DATABASE`      | `gorm_demo` | 初始化创建的数据库名    |
| `MYSQL_USER`          | `gorm`      | 应用连接数据库的用户名   |
| `MYSQL_PASSWORD`      | `gorm`      | 应用连接数据库的密码    |


## **🌐 API 接口文档**

所有接口均位于 `/users` 路径下，请求和响应数据格式均为 JSON。

### **基础路径**

`http://<your-server-ip>:8080/users`

### **1. 创建用户 (POST)**

**请求路径**: `/`

```
// 请求体 (Body)
{   
  "name": "张三",
  "email": "zhangsan@example.com",
  "age": 25
}
```

### **2. 查询用户 (GET)**

**请求路径**: `/`

- **查询所有**: id=0
- **查询单个**: 在 Body 中传入指定 id

```
// 请求体 (Body)
{ "id": 1 }
```

### **3. 更新用户 (PUT)**

**请求路径**: `/`

```
// 请求体 (Body)，根据 ID 更新
{
  "id": 1,
  "name": "李四",
  "age": 26
}
```

### **4. 删除用户 (DELETE)**

**请求路径**: `/`

```
// 请求体 (Body)
{ "id": 1 }
```

### **响应格式**

```
{
  "code": 200,
  "msg": "success",
  "data": { ... }
}
```

## **📂 项目结构**

```
.
├── Dockerfile          # Go 应用 Docker 构建文件
├── docker-compose.yml  # 服务编排文件 (App + MySQL)
├── go.mod              # Go 模块依赖
├── go.sum              # 依赖校验
└── main.go             # 核心程序入口
```

## **🛡️ 故障排查**

- **Q: 启动时报错** `dial tcp ... connection refused`
  - A: 这通常是因为 Go 应用启动速度过快，而 MySQL 容器尚未初始化完成。建议等待 30 秒后重试，或执行 `docker compose restart app`。
- **Q: 如何查看日志？**
  - A: 使用命令 `docker compose logs -f` 查看实时日志输出。

