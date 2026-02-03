package controller

import (
	"context"
	"fmt"

	"demo/protobuf/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// User 实现 protobuf 接口
type User struct {
	user.UnimplementedUserServer
}

func (s *User) GetOne(ctx context.Context, req *user.GetOneRequest) (*user.GetOneResponse, error) {
	fmt.Printf("Received RPC request for User ID: %d\n", req.Id)

	// 模拟数据库数据
	switch req.Id {
	case 100:
		return &user.GetOneResponse{
				Id:   100,
				Name: "John Doe",
				Role: "Admin",
			},
			nil
	case 101:
		return &user.GetOneResponse{
				Id:   101,
				Name: "Jane Smith",
				Role: "User",
			},
			nil
	}

	return nil, status.Errorf(codes.NotFound, "user with ID %d not found", req.Id)
}
