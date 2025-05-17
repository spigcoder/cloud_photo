package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/pkg/common/constant"

	"github.com/mojocn/base64Captcha"
	"go.uber.org/zap"
)

// SetCaptcha 生成验证码
func (c *captchaRepo) SetCaptcha() (*biz.CaptchaCode, error) {
	store := GetRedisStore(c.data.rdb)
	driver := base64Captcha.DriverMath{
		Height:     80,
		Width:      240,
		NoiseCount: 0,
		//Fonts:      []string{"ApothecaryFont.ttf"},
	}
	captcha := base64Captcha.NewCaptcha(&driver, store)
	id, b64s, _, err := captcha.Generate()
	if err != nil {
		zap.L().Error("Generate captcha failed", zap.Error(err))
		return nil, err
	}
	captchaCode := biz.CaptchaCode{
		Id:        id,
		Base64Img: b64s,
	}
	return &captchaCode, nil
}

// VerifyCaptcha 校验验证码
func (c captchaRepo) VerifyCaptcha(ctx context.Context, verifyCode *biz.VerifyCode) bool {
	store := GetRedisStore(c.data.rdb)
	isOk := store.Verify(verifyCode.Id, verifyCode.CodeValue, false)
	if isOk {
		store.redisClient.Del(ctx, constant.RedisCaptcha+verifyCode.Id)
	}
	return isOk
}
