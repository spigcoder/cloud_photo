package main

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"flag"
	"fmt"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

var connPool = sync.Pool{
	New: func() any {
		// 连接到服务
		addr := flag.String("addr", "localhost:8102", "the address to connect to")
		opts := []grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithWriteBufferSize(1024 * 1024 * 1), // 默认32KB
			grpc.WithReadBufferSize(1024 * 1024 * 1),  // 默认32KB,
			grpc.WithKeepaliveParams(keepalive.ClientParameters{
				Time:                10 * time.Minute,
				Timeout:             10 * time.Second,
				PermitWithoutStream: false,
			}),
		}
		conn, err := grpc.Dial(*addr, opts...)
		if err != nil {
			log.Fatalf("did not connect: %v", err)
		}
		return conn
	},
}

func GetConn() *grpc.ClientConn { // 获取客户端连接
	return connPool.Get().(*grpc.ClientConn)
}

func CloseConn(conn *grpc.ClientConn) { // 关闭客户端连接
	connPool.Put(conn)
}

func grpcGateway() {

}

func main() {
	conn := GetConn()
	if conn != nil {
		defer CloseConn(conn)
	} else {
		log.Fatalf("connection nil")
	}
	// 请求服务
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	// 新建客户端
	client := v1.NewCaptchaServiceClient(conn)
	captcha, err := client.CreateCaptcha(ctx, &v1.CreateCaptchaRequest{})
	if err != nil {
		log.Fatalf("CreateCaptcha failed: %v", err)
	}
	fmt.Println(captcha)
}
