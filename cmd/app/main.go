package main

import (
	"dream_cloud_chart/internal/conf"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/gin-gonic/gin"

	"github.com/go-kratos/kratos/v2/transport/http"

	"github.com/go-kratos/kratos/v2/middleware/tracing"

	"go.opentelemetry.io/otel/sdk/resource"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"go.opentelemetry.io/otel/exporters/jaeger"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string
	// Version is the version of the compiled software.
	Version string
	// flag conf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

// getSourceDir 获取当前源码文件路径
func getSourceDir() string {
	// 获取当前源码文件路径
	_, filename, _, _ := runtime.Caller(0)
	// 返回当前源码文件所在目录
	return filepath.Dir(filename)
}

// 初始化函数 程序执行时会默认执行该函数
func init() {
	// 打印当前工作目录和解析后的配置路径
	wd, _ := os.Getwd()
	absPath, _ := filepath.Abs(flagconf)
	fmt.Printf("Current Working Directory: %s\n", wd)
	fmt.Printf("Config Path Attempted: %s\n", absPath)

	fmt.Printf("init init\n")
	// 计算当对于源码文件(当前文件)的配置路径
	configPath := filepath.Join(getSourceDir(), "../../configs/config.yaml")
	// 通过命令行参数绑定配置文件路径 将命令行中的参数赋值给flagconf conf命令行参数 value是默认值 usage是说明文本
	flag.StringVar(&flagconf, "conf", configPath, "config path, eg: -conf config.yaml")
	fmt.Printf("init ok\n")
}

// kratos框架创建kratos实例 其中该实例包含网关服务 如需添加网关,请在server中依赖注入后再添加到这里
func newApp(logger log.Logger, conf *conf.Server, hs *http.Server, gin *gin.Engine) *kratos.App {
	// 集成gin框架
	httpSrv := http.NewServer(
		http.Address(conf.Http.Addr),
		http.Timeout(conf.Http.ReadTimeout.AsDuration()), //添加超时时间
	)
	httpSrv.HandlePrefix("/gin", gin)
	httpSrv.HandlePrefix("/v1", hs)
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}), // 元数据 默认为空 通过HTTP Header 进行传递
		kratos.Logger(logger),
		kratos.Server(
			//gs, // grpc 服务 gs *grpc.Server,
			httpSrv,
			//hs, // http 服务 用于注册其他服务的grpc
		),
	)
}

// Set global trace provider 链路追踪 微服务时需要 暂时无需使用
func setTracerProvider(url string) error {
	// Create the Jaeger exporter
	exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(url)))
	if err != nil {
		return err
	}
	tp := tracesdk.NewTracerProvider(
		// Set the sampling rate based on the parent span to 100%
		tracesdk.WithSampler(tracesdk.ParentBased(tracesdk.TraceIDRatioBased(1.0))),
		// Always be sure to batch in production.
		tracesdk.WithBatcher(exp),
		// Record information about this application in an Resource.
		tracesdk.WithResource(resource.NewSchemaless(
			semconv.ServiceNameKey.String(Name),
			attribute.String("env", "dev"),
		)),
	)
	otel.SetTracerProvider(tp)
	return nil
}

func main() {
	flag.Parse() // 解析命令行参数

	// 加载日志服务
	logger := log.With(log.NewStdLogger(os.Stdout), // 输出到标准输出
		"ts", log.DefaultTimestamp, // 时间戳
		"caller", log.DefaultCaller, //日志调用的代码位置 (文件名和行号)
		"service.id", id, // 服务ID
		"service.name", Name, // 服务名称
		"service.version", Version, // 服务版本
		"trace.id", tracing.TraceID(), //分布式追踪 ID
		"span.id", tracing.SpanID(), // 当前 Span ID
	)
	//读取配置文件
	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer func(c config.Config) {
		err := c.Close()
		if err != nil {
		}
	}(c)
	if err := c.Load(); err != nil {
		panic(err)
	}
	//映射配置文件
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// 服务启动
	app, cleanup, err := initApp(logger, bc.Ai, bc.Server, bc.Data, bc.Auth, bc.Casbin, bc.Oss)
	if err != nil {
		panic(err)
	}
	defer cleanup()
	_ = logger.Log(log.Level(1), "starting service at"+bc.Server.Http.Addr)
	// start and wait for stop signal
	if err := app.Run(); err != nil {
		fmt.Printf("app run failed, err:%v\n", err)
		panic(err)
	}
}
