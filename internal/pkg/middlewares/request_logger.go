package middlewares

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// RequestLogger 请求路径日志中间件
func RequestLogger(logger log.Logger) middleware.Middleware {
	return middleware.Middleware(func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 获取传输信息
			if tr, ok := transport.FromServerContext(ctx); ok {
				// 获取操作名称（gRPC方法或HTTP路径）
				operation := tr.Operation()
				
				// 如果是HTTP请求，获取更详细的信息
				if ht, ok := tr.(http.Transporter); ok {
					path := ht.Request().URL.Path
					method := ht.Request().Method
					query := ht.Request().URL.RawQuery
					
					// 记录详细的请求信息
					logMsg := fmt.Sprintf("[HTTP请求] 方法: %s, 路径: %s, 操作: %s", method, path, operation)
					if query != "" {
						logMsg += fmt.Sprintf(", 查询参数: %s", query)
					}
					
					log.NewHelper(logger).Infof(logMsg)
				} else {
					// gRPC请求
					log.NewHelper(logger).Infof("[gRPC请求] 操作: %s", operation)
				}
			}
			
			// 继续执行下一个中间件
			return handler(ctx, req)
		}
	})
}