package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	util "dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/go-kratos/kratos/v2/log"
)

type UserListCondition struct {
	UserName string
	RoleId   int32
	Status   int32
}

type SysUserRepo interface {
	Save(ctx context.Context, user *model.SysUser) (*model.SysUser, error)
	Delete(ctx context.Context, id int64) error
	UpdateByID(ctx context.Context, id int64, user *model.SysUser) error
	Create(ctx context.Context, g *model.SysUser) (*model.SysUser, error)

	FindByUsername(ctx context.Context, username string) (*model.SysUser, error)

	FindByID(ctx context.Context, id int64) (*model.SysUser, error)
	ListPage(ctx context.Context, page, size int32, condition UserListCondition) ([]*model.SysUser, error)
	Count(ctx context.Context, condition UserListCondition) (int32, error)
	CountByRoleId(ctx context.Context, roleId int64) (int64, error)

	// FindAll 全量查询 慎用
	FindAll(ctx context.Context) ([]*model.SysUser, error)

	// FindDelete 查询软删除后的数据 非安全方法
	//慎用
	FindDelete(ctx context.Context) ([]*model.SysUser, error)
}

type SysUserUseCase struct {
	userRepo   SysUserRepo
	snow       *SnowflakeUseCase
	casbinRole *CasbinRuleUseCase
	tx         Transaction

	log         *log.Helper
	severConfig *conf.Server
}

func NewSysUserUseCase(repo SysUserRepo, logger log.Logger, conf *conf.Server, snow *SnowflakeUseCase, casbinRule *CasbinRuleUseCase, tx Transaction) *SysUserUseCase {
	return &SysUserUseCase{userRepo: repo, log: log.NewHelper(logger), severConfig: conf, snow: snow, casbinRole: casbinRule, tx: tx}
}

func (uc *SysUserUseCase) CreateSysUser(ctx context.Context, u *model.SysUser) (*model.SysUser, error) {
	uc.log.WithContext(ctx).Infof("CreateSysUser:%v", u)
	u.Password = util.BcryptHash(u.Password)
	// 获取当前登录管理员
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	u.CreateBy = claims.Nickname
	u.UpdateBy = claims.Nickname
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	//检查账号是否存在
	user, err := uc.userRepo.FindByUsername(ctx, u.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return uc.userRepo.Create(ctx, u)
	} else {
		return user, constant.ErrUserAccountExisted
	}
}

func (uc *SysUserUseCase) SysUserRegister(ctx context.Context, u *model.SysUser) (*model.SysUser, error) {
	uc.log.WithContext(ctx).Infof("CreateSysUser:%v", u)
	u.Password = util.BcryptHash(u.Password)
	u.NickName = u.Username
	u.UID = uc.snow.GenOnlyId()
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	u.RoleID = constant.RoleUserCode
	//检查账号是否存在
	user, err := uc.userRepo.FindByUsername(ctx, u.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		uc.tx.Transaction(ctx, func(ctx context.Context) error {
			uc.userRepo.Create(ctx, u)
			// 注册的时候默认给用户分配用户角色
			err := uc.casbinRole.CasbinRoleAddParent(ctx, &model.CasbinRule{
				Ptype: "g",
				V0:    u.Username,
				V1:    constant.RoleUser,
			})
			if err != nil {
				return err
			}
			return nil
		})
		return u, nil
	} else {
		return user, constant.ErrUserAccountExisted
	}
}

func (uc *SysUserUseCase) UpdateSysUser(ctx context.Context, u *model.SysUser) error {
	uc.log.WithContext(ctx).Infof("UpdateSysUser:%v", u)
	oldUser, err := uc.userRepo.FindByID(ctx, u.UID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return constant.ErrUserNotFound
		}
		return err
	}
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	u.UID = oldUser.UID
	u.Password = oldUser.Password
	u.UpdateBy = claims.Nickname
	u.CreateBy = oldUser.CreateBy
	return uc.userRepo.UpdateByID(ctx, u.UID, u)
}

func (uc *SysUserUseCase) DeleteSysUser(ctx context.Context, id int64) error {
	uc.log.WithContext(ctx).Infof("DeleteSysUser:%v", id)
	return uc.userRepo.Delete(ctx, id)
}

func (uc *SysUserUseCase) FindSysUserById(ctx context.Context, id int64) (*model.SysUser, error) {
	return uc.userRepo.FindByID(ctx, id)
}

func (uc *SysUserUseCase) ListPage(ctx context.Context, req *v1.ListSysUserRequest) (users []*model.SysUser, total int32, err error) {
	var condition = UserListCondition{
		UserName: req.Username,
		Status:   req.Status,
		RoleId:   req.RoleId,
	}
	total, err = uc.userRepo.Count(ctx, condition)
	if err != nil {
		return
	}
	users, err = uc.userRepo.ListPage(ctx, req.Page, req.Size, condition)
	return
}

func (uc *SysUserUseCase) CountByRoleId(ctx context.Context, roleId int64) (int64, error) {
	return uc.userRepo.CountByRoleId(ctx, roleId)
}
func (uc *SysUserUseCase) ChangeStatus(ctx context.Context, id int64, status int32) error {
	user, err := uc.FindSysUserById(ctx, id)
	if err != nil {
		return err
	}
	user.Status = status
	_, err = uc.userRepo.Save(ctx, user)
	return err
}
func (uc *SysUserUseCase) UpdatePassword(ctx context.Context, id int64, newPwd, oldPwd string) error {
	user, err := uc.FindSysUserById(ctx, id)
	if err != nil {
		return err
	}
	if !util.BcryptCheck(oldPwd, user.Password) {
		return constant.ErrUserOldPassword
	}
	user.Password = util.BcryptHash(newPwd)
	_, err = uc.userRepo.Save(ctx, user)
	return err
}

func (uc *SysUserUseCase) UpdatePasswordByAdmin(ctx context.Context, id int64, newPwd string) error {
	user, err := uc.FindSysUserById(ctx, id)
	if err != nil {
		return err
	}
	user.Password = util.BcryptHash(newPwd)
	_, err = uc.userRepo.Save(ctx, user)
	return err
}
