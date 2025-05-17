package middlewares

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
)

// RateLimitMiddleware 令牌桶
// fillInterval 令牌补充速率
// cap 令牌总量
func RateLimitMiddleware(fillInterval time.Duration, cap int64) gin.HandlerFunc {
	bucket := ratelimit.NewBucket(fillInterval, cap)
	return func(c *gin.Context) {
		// 如果获取不到令牌就返回
		// bucket.TakeAvailable(1) 大于0意思是号要等带
		if bucket.TakeAvailable(1) > 0 {
			c.String(http.StatusTooManyRequests, "too many requests")
			c.Abort()
			return
		}
		//取到了 继续执行
		c.Next()
	}
}
