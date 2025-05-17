package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	util "dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type AuthUseCase struct {
	key      string
	expire   time.Duration
	userRepo SysUserRepo
	roleRepo SysRoleRepo
	log      *log.Helper
}

func NewAuthUseCase(conf *conf.Auth, userRepo SysUserRepo, roleRepo SysRoleRepo, logger log.Logger) *AuthUseCase {
	return &AuthUseCase{
		key:      conf.User.UserSecretKey,
		expire:   conf.User.UserTtl.AsDuration(),
		userRepo: userRepo,
		roleRepo: roleRepo,
		log:      log.NewHelper(logger),
	}
}

func (receiver *AuthUseCase) Login(ctx context.Context, req *v1.SysUserLoginRequest) (token string, expireAt int64, user *model.SysUser, pErr error) {
	// get user
	user, err := receiver.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		pErr = constant.ErrUserAccountOrPassword
		return
	}
	if user.Status == constant.StatusUserForbidden {
		pErr = constant.ErrUserAccountHasException
		return
	}

	if !util.BcryptCheck(req.Password, user.Password) {
		pErr = constant.ErrUserAccountOrPassword
		return
	}

	role, err := receiver.roleRepo.FindByID(ctx, user.RoleID)
	if err != nil {
		pErr = err
		return
	}

	// generate token
	expire := time.Now().Add(receiver.expire)
	token, err = authz.NewToken(receiver.key, expire, user.UID, user.RoleID, role.RoleKey, user.NickName)
	if err != nil {
		pErr = constant.ErrUserLoginFail
		return
	}
	expireAt = expire.Unix()
	return
}
