package server

import (
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/pkg/middlewares"
	"dream_cloud_chart/internal/service"

	"github.com/gin-gonic/gin"
)

// SetupGinRoute 配置gin路由
func SetupGinRoute(conf *conf.Server, websocket *service.WebSocketService) *gin.Engine {

	// 搭建gin路由接口
	if conf.Env.String() == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode) // gin设置成发布模式
	}
	r := gin.New()
	// 添加中间件
	r.Use(middlewares.Cors())
	// 创建路由方法
	api := r.Group("/gin")
	// 配置路由 captcha
	api.GET("/ping", func(c *gin.Context) {})
	chatRouter := api.Group("/chat")
	//chatRouter.Use(middlewares.JWTAuthMiddleware())
	{
		chatRouter.GET("/wb", func(c *gin.Context) {
			websocket.Chat(c, c.Writer, c.Request)
		})
	}

	// 文件路由
	//file := api.Group("/file")
	//file.POST("/upload", UploadFileHandler)

	// captcha 验证码路由
	//captchaRouter := api.Group("/captcha")
	//captchaRouter.GET("/captcha", func(ctx *gin.Context) {
	//	captcha, err := captcha.CreateCaptcha(ctx, &v1.CreateCaptchaRequest{})
	//	if err != nil {
	//		responseUtil.ResponseError(ctx, responseUtil.CODE_SYSTEM_ERROR)
	//	}
	//	responseUtil.ResponseSuccess(ctx, captcha)
	//})

	////pprof.Register(r)
	//r.NoRoute(func(c *gin.Context) {
	//	c.JSON(http.StatusOK, gin.H{
	//		"msg": "404",
	//	})
	//})
	return r
}
