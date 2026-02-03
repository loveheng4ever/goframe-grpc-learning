package main

import (
	"demo/protobuf/user"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	s := g.Server()

	s.BindHandler("/user/:id", func(r *ghttp.Request) {
		id := r.Get("id").Uint32()

		// 使用标准 gRPC 建立连接 (不安全模式，仅供测试)
		conn, err := grpc.NewClient("127.0.0.1:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			r.Response.WriteStatus(500, err.Error())
			return
		}
		defer func() {
			if err := conn.Close(); err != nil {
				r.Response.WriteStatus(500, err.Error())
			}
		}()

		client := user.NewUserClient(conn)

		res, err := client.GetOne(r.Context(), &user.GetOneRequest{
			Id: id,
		})

		if err != nil {
			r.Response.WriteJson(g.Map{
				"error": err.Error(),
			})
			return
		}

		r.Response.WriteJson(res)
	})

	s.SetPort(8080)
	s.Run()
}
