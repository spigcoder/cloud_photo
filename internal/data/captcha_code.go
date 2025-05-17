package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/pkg/common/constant"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

type captchaRepo struct {
	data *Data
	log  *log.Helper
}

// NewCaptchaRepo .
func NewCaptchaRepo(data *Data, logger log.Logger) biz.CaptchaRepo {
	return &captchaRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

type RedisStore struct {
	redisClient *redis.Client
	mtx         sync.Mutex
}

// Set 保存验证码
func (r *RedisStore) Set(id string, value string) error {
	r.mtx.Lock()
	ctx := context.Background()
	err := r.redisClient.Set(ctx, constant.RedisCaptcha+id, value, 1*time.Minute).Err()
	r.mtx.Unlock()
	return err
}

// Get 获取验证码
func (r *RedisStore) Get(id string, clear bool) string {
	r.mtx.Lock()
	defer r.mtx.Unlock()
	ctx := context.Background()
	val, err := r.redisClient.Get(ctx, constant.RedisCaptcha+id).Result()
	if err != nil {
		return ""
	}
	if clear {
		r.redisClient.Del(ctx, constant.RedisCaptcha+id)
	}
	return val
}

// Verify 对比验证码是否正确
func (r *RedisStore) Verify(id, answer string, clear bool) bool {
	if id == "" || answer == "" {
		return false
	}
	v := r.Get(id, clear)
	return v != "" && v == answer
}

func GetRedisStore(redisClient *redis.Client) *RedisStore {
	return &RedisStore{
		redisClient: redisClient,
		mtx:         sync.Mutex{},
	}
}
