package server

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/pkg/middlewares"
	"dream_cloud_chart/internal/service"
	"dream_cloud_chart/pkg/common/constant"

	"github.com/gorilla/handlers"

	kerrors "github.com/go-kratos/kratos/v2/errors"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	"google.golang.org/protobuf/encoding/protojson"

	"encoding/json"
	stdhttp "net/http"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/kratos/v2/transport/http/pprof"
)

// NewHTTPServer new a HTTP server.
func NewHTTPServer(logger log.Logger,
	s *conf.Server,
	a *conf.Auth,
	captcha *service.CaptchaService,
	user *service.SysUserService,
	file *service.FileUploadService,
	role *service.RolesService,
	snow *service.SnowflakeService,
	picture *service.PictureService,
	ca biz.CasbinRuleRepo,
	apis *service.ApisService,
	space *service.SpaceService,
	analyze *service.AnalyzeService,
	spaceUser *service.SpaceUserService,
) *http.Server {
	// 添加中间件
	opts := []http.ServerOption{
		//添加跨域设置
		http.Filter(handlers.CORS(
			// AllowedHeaders 无法设置为 * 必须添加需要值
			handlers.AllowedHeaders([]string{"Accept", "Accept-Language", "Content-Language", "Origin", "Content-Type", "Content-Length", "Accept-Encoding", "Authorization", "X-Domain"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
			handlers.AllowedOrigins([]string{"*"}),
			//handlers.AllowCredentials(),
		)),
		http.Middleware(
			recovery.Recovery(),
			logging.Server(logger),
			middlewares.RequestLogger(logger), // 添加请求路径日志中间件
			middlewares.Auth(a, ca),
			//middlewares.MiddlewareCors(),
		),
		http.ResponseEncoder(EncoderResponse()),
		http.ErrorEncoder(ErrorEncoderResponse()),
	}
	if s.Http.Network != "" {
		opts = append(opts, http.Network(s.Http.Network))
	}
	if s.Http.Addr != "" {
		opts = append(opts, http.Address(s.Http.Addr))
	}
	if s.Http.ReadTimeout.String() != "" {
		opts = append(opts, http.Timeout(s.Http.ReadTimeout.AsDuration()))
	}

	srv := http.NewServer(opts...)
	// 注册服务
	v1.RegisterRolesServiceHTTPServer(srv, role)
	v1.RegisterCaptchaServiceHTTPServer(srv, captcha)
	v1.RegisterSysUserServiceHTTPServer(srv, user)
	v1.RegisterSnowflakeServiceHTTPServer(srv, snow)
	v1.RegisterFileLoadServiceHTTPServer(srv, file)
	v1.RegisterPictureServiceHTTPServer(srv, picture)
	v1.RegisterApisServiceHTTPServer(srv, apis)
	v1.RegisterSpaceServiceHTTPServer(srv, space)
	v1.RegisterAnalyzeServiceHTTPServer(srv, analyze)
	v1.RegisterSpaceUserServiceHTTPServer(srv, spaceUser)
	// 文件上传要单开了
	// 上传文件的路由
	r := srv.Route("/")
	v1group := r.Group("/v1")
	v1group.POST("/file/upload", func(ctx http.Context) error {
		http.SetOperation(ctx, "/api.go_web.v1.FileLoadService/UploadFile")
		var response v1.FileLoadResponse
		// 中间件回调 会影响响应时长 可能会造成context超时
		h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return file.FileLoad(ctx, nil)
		})
		out, err := h(ctx, &response)
		if err != nil {
			return err
		}
		reply := out.(*v1.FileLoadResponse)
		return ctx.Result(200, reply)
	})

	// 上传图片并且获取文件内容
	v1group.POST("/file/parse", func(ctx http.Context) error {
		http.SetOperation(ctx, "/api.go_web.v1.FileLoadService/UploadFileAndParse")
		var response v1.FileLoadPictureAndParseResponse
		h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return file.FileLoadPictureAndParse(ctx, &v1.FileLoadPictureAndParseRequest{
				Pid: "",
			})
		})
		out, err := h(ctx, &response)
		if err != nil {
			return err
		}
		reply := out.(*v1.FileLoadPictureAndParseResponse)
		return ctx.Result(200, reply)
	})

	srv.Handle("/debug/pprof/", pprof.NewHandler())
	return srv
}

// jsonMarshal 自定义请求返回结构体 结构体类型CommonResponse由grpc框架生成
func jsonMarshal(res *v1.CommonResponse) ([]byte, error) {
	// protojson将 Protocol Buffer 消息转为 JSON EmitUnpopulated为true确保零值也被输出
	newProto := protojson.MarshalOptions{EmitUnpopulated: true}
	output, err := newProto.Marshal(res)
	if err != nil {
		return nil, err
	}
	// 将结果反序列化为map[string]
	var stuff map[string]any
	if err := json.Unmarshal(output, &stuff); err != nil {
		return nil, err
	}

	// 删除data中的@type
	if stuff["data"] != nil {
		// 断言后
		delete(stuff["data"].(map[string]any), "@type")
	}
	//生成带缩进的格式化 JSON 前缀字符"" 后缀字符"  "
	return json.MarshalIndent(stuff, "", "  ")
}

// EncoderResponse 统一处理grpc以及常规http请求
func EncoderResponse() http.EncodeResponseFunc {
	// 创建HTTP 响应编码器工厂函数
	/*
		w - 标准 HTTP 响应写入器
		request - HTTP 请求对象
		i - 要编码的任意类型响应数据
	*/
	return func(w stdhttp.ResponseWriter, request *stdhttp.Request, i interface{}) error {
		// 创建响应对象
		resp := &v1.CommonResponse{
			Code:    0,
			Message: "",
		}
		var data []byte
		var err error
		// 判断响应数据是否为 proto.Message 类型
		if m, ok := i.(proto.Message); ok {
			// 将 Protobuf 消息包装为 Any 类型
			payload, err := anypb.New(m)
			if err != nil {
				return err
			}
			resp.Data = payload
			// 序列化为json格式
			data, err = jsonMarshal(resp)
			if err != nil {
				return err
			}
		} else {
			// 如果不是 proto.Message 类型，则直接序列化为 JSON
			dataMap := map[string]interface{}{
				"code":    200,
				"message": "",
				"data":    i,
			}
			data, err = json.Marshal(dataMap)
			if err != nil {
				return err
			}
		}
		// 写入响应头 确保客户端正确解析JSON
		w.Header().Set("Content-Type", "application/json")
		//w.Header().Set("Access-Control-Allow-Origin", "*")
		//w.Header().Set("Access-Control-Allow-Headers", "*")
		_, err = w.Write(data)
		if err != nil {
			return err
		}
		return nil
	}
}

// CommonErrorResponse 自定义错误结构体
type CommonErrorResponse struct {
	Code    int    ` json:"code,omitempty"`
	Message string ` json:"message,omitempty"`
	Data    string `json:"data,omitempty"`
}

// FromError try to convert an error to *CommonErrorResponse.
func FromError(err *kerrors.Error) *CommonErrorResponse {
	if err == nil {
		return nil
	}
	return &CommonErrorResponse{Code: int(err.Code), Message: err.Message}
}

// ErrorEncoderResponse 统一处理gRPC以及常规HTTP请求的错误响应
func ErrorEncoderResponse() http.EncodeErrorFunc {
	return func(w stdhttp.ResponseWriter, r *stdhttp.Request, err error) {
		// 1. 错误类型断言和安全处理
		kerror, ok := err.(*kerrors.Error)
		code := 404
		if !ok {
			// 如果不是预期的错误类型，返回500内部服务器错误
			kerror = constant.ErrSystem
			code = constant.SYSTEM_BUSY_ERROR / 100
		}
		// 2. 转换错误为标准化响应
		se := FromError(kerror)

		// 3. 获取编码器
		codec, _ := http.CodecForRequest(r, "Accept")
		// 4. 序列化错误响应
		body, err := codec.Marshal(se)
		if err != nil {
			w.WriteHeader(stdhttp.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":500,"message":"failed to marshal error"}`))
			return
		}

		// 5. 设置响应头
		w.Header().Set("Content-Type", "application/"+codec.Name())
		w.Header().Set("X-Content-Type-Options", "nosniff")
		//w.Header().Set("Access-Control-Allow-Origin", "*")
		//w.Header().Set("Access-Control-Allow-Headers", "*")
		// 6. 写入响应 /100 是因为我们自定义错误码5位 太长了 前三位是http状态码 取前三位正好响应回去
		w.WriteHeader(code)
		_, _ = w.Write(body)
	}
}
