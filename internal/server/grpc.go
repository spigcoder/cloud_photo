package server

import (
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(logger log.Logger,
	conf *conf.Server,
	captcha *service.CaptchaService,
	user *service.SysUserService,
	file *service.FileUploadService,
	role *service.RolesService,
	snow *service.SnowflakeService,
	picture *service.PictureService,
	analyze *service.AnalyzeService,
	apis *service.ApisService,
) *grpc.Server {
	// rpc中间件
	opts := []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			logging.Server(logger),
			validate.Validator(),
		),
	}
	if conf.Grpc.Network != "" {
		opts = append(opts, grpc.Network(conf.Grpc.Network))
	}
	if conf.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(conf.Grpc.Addr))
	}
	if conf.Grpc.Timeout.String() != "" {
		opts = append(opts, grpc.Timeout(conf.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	// 注册服务
	v1.RegisterRolesServiceServer(srv, role)
	v1.RegisterCaptchaServiceServer(srv, captcha)
	v1.RegisterSysUserServiceServer(srv, user)
	v1.RegisterSnowflakeServiceServer(srv, snow)
	v1.RegisterFileLoadServiceServer(srv, file)
	v1.RegisterPictureServiceServer(srv, picture)
	v1.RegisterAnalyzeServiceServer(srv, analyze)
	v1.RegisterApisServiceServer(srv, apis)
	return srv
}
