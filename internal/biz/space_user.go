package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	"dream_cloud_chart/pkg/common/constant"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/go-kratos/kratos/v2/log"
)

type SpaceUserCondition struct {
	SpaceId   int64
	UserId    int64
	Id        int64
	SpaceRole string
}

type SpaceUserRepo interface {
	SpaceUserFind(ctx context.Context, condition *SpaceUserCondition) (*model.SpaceUser, error)
	SpaceUserCreate(ctx context.Context, spaceUser *model.SpaceUser) error
	SpaceUserUpdate(ctx context.Context, spaceUser *model.SpaceUser) error
	SpaceUserQuery(ctx context.Context, condition *SpaceUserCondition) ([]*v1.SpaceUserAndSysUserScan, error)
	SpaceUserDelete(ctx context.Context, id int64) error
	SpaceUserRoleGetById(ctx context.Context, id, spaceId int64) (*model.SpaceUser, error)
	SpaceUserRoleListMy(ctx context.Context, id int64) ([]*v1.SpaceUserListData, error)
	SpaceUserDeleteUser(ctx context.Context, spaceUser *model.SpaceUser) error
}

// SpaceUserUseCase AI use case.
type SpaceUserUseCase struct {
	repo  SpaceUserRepo
	log   *log.Helper
	user  *SysUserUseCase
	space SpaceRepo
}

func NewSpaceUserUseCase(repo SpaceUserRepo, logger log.Logger, user *SysUserUseCase, space SpaceRepo) *SpaceUserUseCase {
	return &SpaceUserUseCase{
		log:   log.NewHelper(logger),
		repo:  repo,
		user:  user,
		space: space,
	}
}

// SpaceUserCreateValid 团队空间校验 在创建时校验
func (s *SpaceUserUseCase) SpaceUserCreateValid(ctx context.Context, spaceUser *model.SpaceUser) error {
	// 检查目标用户和空间是否存在
	_, err := s.user.FindSysUserById(ctx, spaceUser.UserID)
	if err != nil {
		s.log.Errorf("FindSysUserById %s", err)
		return err
	}
	// 校验是否是包含此空间成员
	_, err = s.repo.SpaceUserFind(ctx, &SpaceUserCondition{UserId: spaceUser.UserID, SpaceId: spaceUser.SpaceID})
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
	} else {
		return constant.ErrSpaceUserHasExist
	}
	// 获取当前用户信息
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return constant.ErrUserAccountHasException
	}
	
	// 检查当前用户是否是空间创建者
	space, err := s.space.FindById(ctx, spaceUser.SpaceID)
	if err != nil {
		return err
	}
	// 如果当前用户是空间创建者，允许创建（这种情况发生在空间创建时添加创建者为管理员）
	if claims.UserID == space.UserID {
		return nil
	}
	
	// 获取当前用户在目标空间中的角色
	find, err := s.repo.SpaceUserFind(ctx, &SpaceUserCondition{
		UserId:  claims.UserID,
		SpaceId: spaceUser.SpaceID,
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 如果当前用户不在空间成员中，且不是空间创建者，则无权限
		return constant.ErrSpaceRoleNotExist
	}
	if err != nil {
		return err
	}
	// 不是管理员无权操作
	if find.SpaceRole != constant.SpaceRoleAdmin {
		return constant.ErrSpaceRoleNotExist
	}
	// 无需创建新用户 返回当前用户在目标空间中的信息
	return nil
}

// SpaceUserEditAndDeleteValid 团队空间编辑校验 编辑删除时校验
func (s *SpaceUserUseCase) SpaceUserEditAndDeleteValid(ctx context.Context, spaceUser *model.SpaceUser) error {
	// 检查目标用户和空间是否存在
	_, err := s.user.FindSysUserById(ctx, spaceUser.UserID)
	if err != nil {
		return err
	}
	spaces, err := s.space.FindById(ctx, spaceUser.SpaceID)
	if err != nil {
		return err
	}
	// 空间创建者 无法修改自己
	if spaceUser.UserID == spaces.UserID {
		return constant.ErrSpaceUserNotEdit
	}
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return constant.ErrUserAccountHasException
	}
	// 获取当前用户在目标空间中的角色
	find, err := s.repo.SpaceUserFind(ctx, &SpaceUserCondition{
		UserId:  claims.UserID,
		SpaceId: spaceUser.SpaceID,
	})
	// 不是管理员无权操作
	if find.SpaceRole != constant.SpaceRoleAdmin {
		return constant.ErrSpaceRoleNotExist
	}
	return nil
}

// FillSpaceUserRole 信息填充
func (s *SpaceUserUseCase) FillSpaceUserRole(ctx context.Context, spaceUser *model.SpaceUser) error {
	switch spaceUser.SpaceRole {
	case constant.SpaceRoleReview:
		*spaceUser = model.SpaceUser{
			SpaceRole: constant.SpaceRoleReview,
			SpaceID:   spaceUser.SpaceID,
			UserID:    spaceUser.UserID,
			ID:        spaceUser.ID,
			CreatedAt: spaceUser.CreatedAt,
			EditAt:    spaceUser.EditAt,
		}
		return nil
	case constant.SpaceRoleEditor:
		*spaceUser = model.SpaceUser{
			SpaceRole: constant.SpaceRoleEditor,
			SpaceID:   spaceUser.SpaceID,
			UserID:    spaceUser.UserID,
			ID:        spaceUser.ID,
			CreatedAt: spaceUser.CreatedAt,
			EditAt:    spaceUser.EditAt,
		}
		return nil
	case constant.SpaceRoleAdmin:
		*spaceUser = model.SpaceUser{
			SpaceRole: constant.SpaceRoleAdmin,
			SpaceID:   spaceUser.SpaceID,
			UserID:    spaceUser.UserID,
			ID:        spaceUser.ID,
			CreatedAt: spaceUser.CreatedAt,
			EditAt:    spaceUser.EditAt,
		}
		return nil
	default: // 默认
		return constant.ErrRoleParent
	}

}

func (s *SpaceUserUseCase) SpaceUserCreate(ctx context.Context, spaceUser *model.SpaceUser) error {
	err := s.SpaceUserCreateValid(ctx, spaceUser)
	// 用户无记录则正常
	if err != nil {
		return err
	}
	now := time.Now()
	spaceUser.CreatedAt = now
	spaceUser.EditAt = now
	if err := s.FillSpaceUserRole(ctx, spaceUser); err != nil {
		return err
	}
	return s.repo.SpaceUserCreate(ctx, spaceUser)
}

func (s *SpaceUserUseCase) SpaceUserEdit(ctx context.Context, spaceUser *model.SpaceUser) error {
	err := s.SpaceUserEditAndDeleteValid(ctx, spaceUser)
	if err != nil {
		return err
	}
	now := time.Now()
	spaceUser.EditAt = now
	if err := s.FillSpaceUserRole(ctx, spaceUser); err != nil {
		return err
	}
	return s.repo.SpaceUserUpdate(ctx, spaceUser)
}

func (s *SpaceUserUseCase) SpaceUserQuery(ctx context.Context, condition *SpaceUserCondition) ([]*v1.SpaceUserAndSysUserScan, error) {
	return s.repo.SpaceUserQuery(ctx, condition)
}

func (s *SpaceUserUseCase) SpaceUserDelete(ctx context.Context, id int64) error {
	return s.repo.SpaceUserDelete(ctx, id)
}

func (s *SpaceUserUseCase) SpaceUserGetRole(ctx context.Context, spaceId int64) (string, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return "", err
	}
	byId, err := s.repo.SpaceUserRoleGetById(ctx, claims.UserID, spaceId)
	if err != nil {
		return "", err
	}
	return byId.SpaceRole, nil
}

// SpaceUserListMy 获取个人参加的空间列表
func (s *SpaceUserUseCase) SpaceUserListMy(ctx context.Context) ([]*v1.SpaceUserListData, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.SpaceUserRoleListMy(ctx, claims.UserID)
}

// SpaceUserDeleteUser 删除用户角色
func (s *SpaceUserUseCase) SpaceUserDeleteUser(ctx context.Context, user *model.SpaceUser) error {
	err := s.SpaceUserEditAndDeleteValid(ctx, user)
	if err != nil {
		return err
	}
	return s.repo.SpaceUserDeleteUser(ctx, user)
}
