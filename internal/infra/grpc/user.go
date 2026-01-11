package grpc

import (
	// "context"
	"fmt"
	"time"

	// pb "github.com/cq-z/void/universal/app/api/app"
	// "google.golang.org/grpc"
	// "google.golang.org/grpc/credentials/insecure"
	// "google.golang.org/protobuf/types/known/emptypb"
)

type UserClient struct {
	// client pb.UserClient
}

func (user *UserClient) Inject(config *Config) {
	// // 1. 连接 gRPC Server
	// conn, err := grpc.Dial(
	// 	config.GrpcClient.Addr,
	// 	grpc.WithTransportCredentials(insecure.NewCredentials()),
	// )
	// if err != nil {
	// 	panic(err)
	// }
	// defer conn.Close()

	// // 2. 创建客户端
	// client := pb.NewUserClient(conn)
	// user.client = client
}

func (user *UserClient) Login(username string, password string) (string, error) {
	time.Sleep(5 * time.Second)
	return "", fmt.Errorf("121212")
	// req := &pb.AuthenticateRequest{
	// 	Username: username,
	// 	Password: password,
	// }
	// // 3. 请求上下文（超时）
	// ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	// defer cancel()
	// resp, err := user.client.Authenticate(ctx, req)
	// if err != nil {
	// 	return "", err
	// }
	// return resp.AccessToken, nil
}
func (user *UserClient) GetUser() (uint64, error) {
	time.Sleep(5 * time.Second)
	return 0, fmt.Errorf("121212")
	// // 3. 请求上下文（超时）
	// ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	// defer cancel()
	// resp, err := user.client.GetUser(ctx, &emptypb.Empty{})
	// if err != nil {
	// 	return 0, err
	// }
	// return resp.Id, nil
}
