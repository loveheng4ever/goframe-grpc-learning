# GoFrame 微服务实战笔记：从零构建 gRPC + REST Gateway

**日期**: 2026-02-03  
**项目**: `goframe-grpc-learning`  
**目标**: 构建一个包含 **User RPC Service (gRPC)** 和 **API Gateway (HTTP/REST)** 的微服务架构，理解两者区别。

---

## 1. 架构概览

*   **User RPC Service**: 纯后端服务，监听 9000 端口，使用 protobuf 协议，提供 `GetOne` 接口。
*   **API Gateway**: 网关服务，监听 8080 端口，对外提供 RESTful HTTP 接口，内部通过 gRPC 调用 User Service。

**目录结构**:
```text
goframe-grpc-learning/
├── api_gateway/      # REST 网关源码
├── user_rpc/         # gRPC 服务源码
├── protobuf/         # .proto 协议定义及生成的 Go 代码
│   └── user/         # 生成的 Go 包 (package user)
├── bin/              # 编译后的二进制文件
└── go.mod            # 依赖管理
```

---

## 2. 环境准备与初始化

### 2.1 检查工具
确保安装了 `go`, `protoc` (Protocol Buffers 编译器) 和 `gf` (GoFrame CLI)。

### 2.2 项目初始化
```bash
mkdir -p goframe-grpc-learning && cd goframe-grpc-learning
go mod init demo  # 初始化 Go Module，模块名为 "demo"
mkdir -p api_gateway user_rpc protobuf
```

### 2.3 安装 Protoc 插件
生成 Go 代码需要以下插件：
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```
*注意：确保 `$GOPATH/bin` 在你的系统 `PATH` 中。*

---

## 3. 核心步骤：定义与生成协议

### 3.1 编写 `protobuf/user.proto`
这是服务间的“合同”。
```protobuf
syntax = "proto3";
package user;
option go_package = "demo/protobuf/user"; // 关键：指定生成的 Go 包路径

service User {
  rpc GetOne (GetOneRequest) returns (GetOneResponse);
}

message GetOneRequest { uint32 id = 1; }
message GetOneResponse { uint32 id = 1; string name = 2; string role = 3; }
```

### 3.2 生成 Go 代码 (踩坑点 1)
使用 `protoc` 命令生成代码。
```bash
# 必须在项目根目录执行
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       protobuf/user.proto
```

**🔴 问题与修复**:
*   **现象**: 初始生成的文件直接位于 `protobuf/` 下，导致 Go 编译时报错 `package demo/protobuf/user is not in std`。
*   **原因**: `go.mod` 模块名为 `demo`，代码中 import `demo/protobuf/user`，Go 期望在 `protobuf/user` 目录下找到代码，但代码在 `protobuf/` 根下。
*   **解决**: 创建子目录并移动文件。
    ```bash
    mkdir -p protobuf/user
    mv protobuf/*.pb.go protobuf/user/
    ```

---

## 4. 服务实现

### 4.1 安装依赖
```bash
go get -u github.com/gogf/gf/v2
go get -u google.golang.org/grpc
go get -u github.com/gogf/gf/contrib/rpc/grpcx/v2
go mod tidy
```

### 4.2 实现 User RPC Service (后端)
*   **文件**: `user_rpc/controller/user.go` (实现逻辑), `user_rpc/main.go` (启动入口), `user_rpc/config.yaml` (端口配置)。
*   **关键代码**:
    ```go
    // 注册服务
    s := grpcx.Server.New()
    user.RegisterUserServer(s.Server, &controller.User{})
    s.Run()
    ```

### 4.3 实现 API Gateway (前端)
*   **文件**: `api_gateway/main.go`
*   **逻辑**: HTTP 请求 -> 解析参数 -> **Dial gRPC (localhost:9000)** -> 调用 RPC -> 返回 JSON。
*   **关键代码**:
    ```go
    // 建立直连 (Insecure 用于本地测试)
    conn, _ := grpc.NewClient("127.0.0.1:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
    client := user.NewUserClient(conn)
    res, _ := client.GetOne(ctx, req)
    ```

---

## 5. 遇到的错误与解决方案 (Troubleshooting)

### 🔴 错误 1: `package demo/protobuf/user is not in std`
*   **场景**: `go run` 或 `go build` 时。
*   **原因**: 本地包导入路径不匹配。Go Module 模式下，import 路径必须与文件系统的目录结构严格对应。
*   **解决**: 确保生成的 `.pb.go` 文件位于 `protobuf/user/` 目录中，与 `go.mod` 中的 module 名 (`demo`) 拼接后路径一致。

### 🔴 错误 2: `502 Bad Gateway` / `Connection Refused`
*   **场景**: `curl` 测试时。
*   **原因**: 本地开发环境设置了 `http_proxy`，导致 curl 试图通过代理访问 `127.0.0.1`。
*   **解决**: 测试命令前加上 `unset http_proxy https_proxy`。

### 🔴 错误 3: 后台进程静默退出
*   **场景**: 使用 `&` 启动服务后，服务立即消失。
*   **原因**: Shell 会话关闭或信号处理问题；或者是错误的 Shell 语法（如 `cmd & && cmd` 是非法的）。
*   **解决**: 
    1. 分开启动命令。
    2. 使用 `nohup` 保持进程运行：`nohup ./bin/server > log 2>&1 &`。
    3. 检查日志 (`cat server.log`) 确认是否有 panic。

### 🔴 错误 4: 编译报错 `undefined: grpcx.ClientConf`
*   **原因**: 库版本更新或 API 记忆偏差。
*   **解决**: 回归本源，使用标准库 `google.golang.org/grpc` 的 `NewClient` 方法，减少对第三方封装库的过度依赖，使代码更清晰、更标准。

---

## 6. 最终运行与测试

### 6.1 编译
```bash
go build -o bin/user_rpc ./user_rpc
go build -o bin/api_gateway ./api_gateway
```

### 6.2 启动
```bash
# 启动 RPC 服务 (后台)
nohup ./bin/user_rpc > user.log 2>&1 &

# 启动 Gateway 服务 (后台)
nohup ./bin/api_gateway > gateway.log 2>&1 &
```

### 6.3 测试命令
```bash
# 确保不走代理
unset http_proxy https_proxy

# 1. 正常请求
curl "http://127.0.0.1:8080/user/100"
# 输出: {"id":100,"name":"John Doe","role":"Admin"}

# 2. 业务逻辑分支
curl "http://127.0.0.1:8080/user/101"
# 输出: {"id":101,"name":"Jane Smith","role":"User"}

# 3. 错误处理
curl "http://127.0.0.1:8080/user/999"
# 输出: {"error":"rpc error: code = NotFound desc = user with ID 999 not found"}
```

---

## 7. 总结：REST vs gRPC

通过本项目，我们直观地看到了：

| 特性 | REST (API Gateway) | gRPC (User Service) |
| :--- | :--- | :--- |
| **对外暴露** | 是 (浏览器/App友好) | 否 (通常仅限内网) |
| **数据格式** | JSON (文本，体积大，易读) | Protobuf (二进制，体积小，高效) |
| **契约** | 松散 (文档约定) | 严格 (.proto 文件强制约束) |
| **调用方式** | URL 路径资源映射 | 像调用本地函数一样调用远程方法 |

**项目状态**: ✅ 已完成并验证。

```