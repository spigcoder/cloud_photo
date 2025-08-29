package middlewares

import (
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/pkg/authz"
	"net/http"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	jwtV5 "github.com/golang-jwt/jwt/v5"
)

// AuthWhiteListHandler 白名单校验（gin HandlerFunc 版本）
func AuthWhiteListHandler() gin.HandlerFunc {
	whiteList := map[string]struct{}{
		"/api.go_web.v1.SysUserService/SysUserLogin":    {},
		"/api.go_web.v1.SysUserService/SysUserRegister": {},
		"/api.go_web.v1.CaptchaService/CreateCaptcha":   {},
		"/v1/*": {},
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		operation := path + ":" + method

		// 精确匹配检查
		if _, ok := whiteList[operation]; ok {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		// 通配符匹配检查
		for pattern := range whiteList {
			if strings.Contains(pattern, "/*") {
				prefix := strings.TrimSuffix(pattern, "/*")
				if strings.HasPrefix(path, prefix) {
					c.AbortWithStatus(http.StatusOK)
					return
				}
			}
		}

		c.Next()
	}
}

// JWTAuthHandler 认证中间件
func JWTAuthHandler(s *conf.Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractToken(c)
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未提供认证令牌"})
			return
		}

		claims := &authz.TokenClaims{}
		token, err := jwtV5.ParseWithClaims(tokenString, claims, func(token *jwtV5.Token) (interface{}, error) {
			return []byte(s.User.UserSecretKey), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的认证令牌"})
			return
		}

		c.Set("claims", claims)
		c.Next()
	}
}

// CasbinAuthHandler 权限中间件
func CasbinAuthHandler(repo biz.CasbinRuleRepo) gin.HandlerFunc {
	enforcer, err := casbin.NewEnforcer(repo.GetModel(), repo.GetAdapter())
	if err != nil {
		panic("初始化Casbin失败: " + err.Error())
	}
	// 无需自动加载权限规则 因为图片本来就是任何登录用户均可上传

	return func(c *gin.Context) {
		// 获取用户信息
		_, exists := c.Get("claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
			return
		}

		user := authz.NewSecurityUser().ParseFromContext(c)
		// 权限校验
		ok, err := enforcer.Enforce(user, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "权限校验错误"})
			return
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "没有访问权限"})
			return
		}

		c.Next()
	}
}

// AuthMiddleware 组合中间件
func AuthMiddleware(s *conf.Auth, repo biz.CasbinRuleRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 中间件链执行顺序
		handlers := []gin.HandlerFunc{
			AuthWhiteListHandler(),
			JWTAuthHandler(s),
			CasbinAuthHandler(repo),
		}

		// 手动执行中间件链
		for _, handler := range handlers {
			handler(c)

			if c.IsAborted() {
				return
			}
		}

		c.Next()
	}
}

// 辅助函数：从请求中提取Token
func extractToken(c *gin.Context) string {
	// 从Header获取
	bearerToken := c.GetHeader("Authorization")
	if len(bearerToken) > 7 && strings.ToUpper(bearerToken[0:7]) == "BEARER " {
		return bearerToken[7:]
	}

	// 从Query参数获取
	return c.Query("token")
}
