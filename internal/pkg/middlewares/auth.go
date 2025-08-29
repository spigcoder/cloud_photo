package middlewares

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/pkg/authz"
	"time"

	jwtV5 "github.com/golang-jwt/jwt/v5"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/tx7do/kratos-casbin/authz/casbin"
)

// AuthWhiteListMatcher 白名单校验器
// operation 格式: grpc /package.Service/Method  其中package路径中的/都替换为.  如果想放行某个全部的服务 /*.Service/*
func AuthWhiteListMatcher() selector.MatchFunc {
	whiteList := make(map[string]struct{})
	whiteList["/api.go_web.v1.SysUserService/SysUserLogin"] = struct{}{}
	whiteList["/api.go_web.v1.SysUserService/SysUserRegister"] = struct{}{}
	whiteList["/api.go_web.v1.CaptchaService/CreateCaptcha"] = struct{}{}
	whiteList["/api.go_web.v1.PictureService/PictureListCache"] = struct{}{}
	whiteList["/api.go_web.v1.PictureService/PictureTagCategory"] = struct{}{}
	return func(ctx context.Context, operation string) bool {
		if _, ok := whiteList[operation]; ok {
			return false
		}

		return true
	}
}

// Auth 认证中间件
func Auth(s *conf.Auth, repo biz.CasbinRuleRepo) middleware.Middleware {
	// selector 加载多个中间件
	return selector.Server(
		// JWT 认证部分  jwt.Server源码中默认配置令牌格式为 Authorization: Bearer <token>
		jwt.Server(
			// 该函数返回配置中的 UserSecretKey
			func(token *jwtV5.Token) (interface{}, error) { return []byte(s.User.UserSecretKey), nil },
			// 签名方法
			jwt.WithSigningMethod(jwtV5.SigningMethodHS256),
			// 自定义 claims 类型为 TokenClaims
			jwt.WithClaims(func() jwtV5.Claims { return &authz.TokenClaims{} }),
		),
		// casbin 权限校验
		casbin.Server(
			// 获取casbin 配置模型
			casbin.WithCasbinModel(repo.GetModel()),
			// 获取casbin 权限规则
			casbin.WithCasbinPolicy(repo.GetAdapter()),
			// 创建安全用户
			casbin.WithSecurityUserCreator(authz.NewSecurityUser),
			// 启用自动加载策略，每30秒刷新一次
			casbin.WithAutoLoadPolicy(true, 30*time.Second),
			//casbin.WithDomainSupport(), // 启用域支持
		),
		// 添加白名单
	).Match(AuthWhiteListMatcher()).Build()
}
