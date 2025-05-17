package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"

	"github.com/bufbuild/protovalidate-go"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/go-kratos/kratos/v2/log"
)

type CaptchaService struct {
	v1.UnimplementedCaptchaServiceServer

	log *log.Helper

	captcha *biz.CaptchaUseCase
}

func NewCaptchaService(captcha *biz.CaptchaUseCase, logger log.Logger) *CaptchaService {
	return &CaptchaService{
		captcha: captcha,
		log:     log.NewHelper(logger),
	}
}

func (cs CaptchaService) CreateCaptcha(ctx context.Context, req *v1.CreateCaptchaRequest) (*v1.CreateCaptchaResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	cs.log.Infof("Captcha input data %v", req)
	ps, err := cs.captcha.SetCaptchaCode(ctx)
	if err != nil {
		return nil, status.Error(codes.Aborted, err.Error())
	}
	return &v1.CreateCaptchaResponse{
		Uuid: ps.Id,
		Img:  ps.Base64Img,
	}, nil
}

func (cs CaptchaService) VerifyCaptcha(ctx context.Context, req *v1.VerifyCaptchaRequest) (*v1.VerifyCaptchaResponse, error) {
	cs.log.Infof("VerifyCaptcha input data %v", req)
	code := biz.VerifyCode{Id: req.Uuid, CodeValue: req.Img}
	b := cs.captcha.VerifyCaptchaCode(ctx, &code)
	if b {
		return nil, nil
	}
	return nil, constant.ErrCaptchaCode
}
