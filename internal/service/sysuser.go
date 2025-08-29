package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	"dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"strconv"

	"github.com/bufbuild/protovalidate-go"
	"github.com/go-kratos/kratos/v2/log"
)

type SysUserService struct {
	//users.UnimplementedUserServiceServer
	log *log.Helper
	v1.UnimplementedSysUserServiceServer
	captcha    *biz.CaptchaUseCase
	user       *biz.SysUserUseCase
	auth       *biz.AuthUseCase
	roleCase   *biz.SysRoleUseCase
	serverConf *conf.Server
}

func NewSysUserService(server *conf.Server, userCase *biz.SysUserUseCase, authCase *biz.AuthUseCase, roleCase *biz.SysRoleUseCase, captchaCase *biz.CaptchaUseCase, logger log.Logger) *SysUserService {

	return &SysUserService{
		log:        log.NewHelper(log.With(logger, "module", "service/sysuser")),
		captcha:    captchaCase,
		user:       userCase,
		auth:       authCase,
		serverConf: server,
		roleCase:   roleCase,
	}
}

func (s *SysUserService) CreateSysUser(ctx context.Context, req *v1.CreateSysUserRequest) (*v1.CreateSysUserResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Uid)
	_, err := s.user.CreateSysUser(ctx, &model.SysUser{
		Username: req.Username,
		Password: req.Password,
		Avatar:   req.Avatar,
		NickName: req.Nickname,
		UID:      int64(atoi),
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateSysUserResponse{}, nil
}
func (s *SysUserService) SysUserLogin(ctx context.Context, req *v1.SysUserLoginRequest) (*v1.SysUserLoginResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	if !s.captcha.VerifyCaptchaCode(ctx, &biz.VerifyCode{Id: req.Uuid, CodeValue: req.Code}) {
		return nil, constant.ErrCaptchaCode
	}
	token, expireAt, user, err := s.auth.Login(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.SysUserLoginResponse{
		Token:    token,
		ExpireAt: expireAt,
		Nickname: user.NickName,
		Uid:      strconv.FormatInt(user.UID, 10),
		Username: user.Username,
		Status:   user.Status,
		Avatar:   user.Avatar,
		RoleId:   int32(user.RoleID),
	}, nil

}
func (s *SysUserService) SysUserUpdatePassword(ctx context.Context, req *v1.SysUserUpdatePasswordRequest) (*v1.SysUserUpdatePasswordResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	err = s.user.UpdatePassword(ctx, claims.UserID, req.Password, req.OldPassword)
	return &v1.SysUserUpdatePasswordResponse{}, err
}

func (s *SysUserService) SysUserUpdatePasswordByAdmin(ctx context.Context, req *v1.SysUserUpdatePasswordByAdminRequest) (*v1.SysUserUpdatePasswordByAdminResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Uid)
	err := s.user.UpdatePasswordByAdmin(ctx, int64(atoi), req.Password)
	return &v1.SysUserUpdatePasswordByAdminResponse{}, err
}

func (s *SysUserService) SysUserUpdate(ctx context.Context, req *v1.SysUserUpdateRequest) (*v1.SysUserUpdateResponse, error) {
	atoi, _ := strconv.Atoi(req.Uid)
	err := s.user.UpdateSysUser(ctx, &model.SysUser{
		Username: req.Username,
		UID:      int64(atoi),
		NickName: req.Nickname,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SysUserUpdateResponse{}, nil
}
func (s *SysUserService) SysUserDelete(ctx context.Context, req *v1.SysUserDeleteRequest) (*v1.SysUserDeleteResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	atoi, err := strconv.Atoi(req.Uid)
	if err != nil {
		return nil, constant.ErrUserNotFound
	}
	err = s.user.DeleteSysUser(ctx, int64(atoi))
	return &v1.SysUserDeleteResponse{}, err
}
func (s *SysUserService) ListSysUser(ctx context.Context, req *v1.ListSysUserRequest) (*v1.ListSysUserResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	users, total, err := s.user.ListPage(ctx, req)
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.SysUserListVO, len(users))
	for i, v := range users {
		replayData[i] = &v1.SysUserListVO{
			Uid:      strconv.FormatInt(v.UID, 10),
			Username: v.Username,
			NickName: v.NickName,
			Status:   v.Status,
			CreateBy: v.CreateBy,
			UpdateBy: v.UpdateBy,
			Avatar:   v.Avatar,
			RoleId:   int32(v.RoleID),
			CreateAt: v.CreatedAt.String(),
			UpdateAt: v.UpdatedAt.String(),
		}
	}
	return &v1.ListSysUserResponse{
		SysUserListVo: replayData,
		Total:         int64(total),
	}, nil
}
func (s *SysUserService) ChangeStatus(ctx context.Context, req *v1.ChangeStatusRequest) (*v1.ChangeStatusResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.UserId)
	err := s.user.ChangeStatus(ctx, int64(atoi), req.Status)
	return &v1.ChangeStatusResponse{}, err
}
func (s *SysUserService) SysUserRegister(ctx context.Context, req *v1.SysUserRegisterRequest) (*v1.SysUserRegisterResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	if !s.captcha.VerifyCaptchaCode(ctx, &biz.VerifyCode{Id: req.Uuid, CodeValue: req.Code}) {
		return nil, constant.ErrCaptchaCode
	}
	
	_, err := s.user.SysUserRegister(ctx, &model.SysUser{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SysUserRegisterResponse{}, nil

}
func (s *SysUserService) SysUserFindById(ctx context.Context, req *v1.SysUserFindByIdRequest) (*v1.SysUserFindByIdResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Uid)
	user, err := s.user.FindSysUserById(ctx, int64(atoi))
	if err != nil {
		return nil, constant.ErrUserNotFound
	}
	return &v1.SysUserFindByIdResponse{
		Avatar:   user.Avatar,
		Nickname: user.NickName,
		Status:   user.Status,
		Uid:      strconv.FormatInt(user.UID, 10),
		Username: user.Username,
		RoleId:   int32(user.RoleID),
	}, nil
}
