package main

import (
	"demo/protobuf/user"
	"demo/user_rpc/controller"

	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
)

func main() {
	s := grpcx.Server.New()
	
	// 注册服务实现
	user.RegisterUserServer(s.Server, &controller.User{})
	
	// 监听端口 (在 config.yaml 或者 默认配置中指定，这里我们简单点，通过环境变量或者默认行为)
	// grpcx 默认如果不配置，会随机端口或者读取配置，为了明确，我们手动设置一下监听地址
	// 但是 grpcx 比较依赖配置文件，为了最简化演示原理，我们这里稍微 Hack 一下或者提供一个 config
	
	// 简单起见，我们用最纯粹的 grpc 启动方式配合 grpcx 的一些特性，
	// 或者直接配置 grpcx 的地址。
	// grpcx 默认读取 `grpc` 配置节点。
    
    // 让我们创建一个 config.yaml 在 user_rpc 目录下，这是最规范的做法。
	s.Run()
}
