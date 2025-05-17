package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/mojocn/base64Captcha"
)

// 默认的验证码类型 但是可以不使用
type configJsonBody struct {
	Id            string
	CaptchaType   string
	VerifyValue   string
	DriverAudio   *base64Captcha.DriverAudio
	DriverString  *base64Captcha.DriverString
	DriverChinese *base64Captcha.DriverChinese
	DriverMath    *base64Captcha.DriverMath
	DriverDigit   *base64Captcha.DriverDigit
}

// CaptchaCode 生成验证码结构体
type CaptchaCode struct {
	Id        string `json:"uuid"`
	Base64Img string `json:"img"`
}

// VerifyCode 校验验证码结构体
type VerifyCode struct {
	Id        string `json:"uuid" form:"uuid"`
	CodeValue string `json:"code" form:"code"`
}

type CaptchaRepo interface {
	// SetCaptcha 验证码生成
	SetCaptcha() (*CaptchaCode, error)
	// VerifyCaptcha 验证码校验
	VerifyCaptcha(ctx context.Context, verifyCode *VerifyCode) bool
}

type CaptchaUseCase struct {
	repo CaptchaRepo
	log  *log.Helper
}

func NewCaptchaUseCase(repo CaptchaRepo, logger log.Logger) *CaptchaUseCase {
	return &CaptchaUseCase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *CaptchaUseCase) SetCaptchaCode(ctx context.Context) (ps *CaptchaCode, err error) {
	ps, err = uc.repo.SetCaptcha()
	if err != nil {
		return
	}
	return
}

func (uc *CaptchaUseCase) VerifyCaptchaCode(ctx context.Context, verifyCode *VerifyCode) (b bool) {
	b = uc.repo.VerifyCaptcha(ctx, verifyCode)
	return
}
