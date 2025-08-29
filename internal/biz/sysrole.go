package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	"dream_cloud_chart/pkg/common/constant"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type SaveCondition struct {
	Ids     []int64
	RoleKey string
}

type SysRoleRepo interface {
	Create(ctx context.Context, role *model.SysRole) error
	Save(ctx context.Context, role *model.SysRole) error
	Delete(ctx context.Context, id ...int64) error
	FindByID(ctx context.Context, id int64) (*model.SysRole, error)
	FindByIDList(ctx context.Context, ids ...int64) ([]*model.SysRole, error)
	FindAll(ctx context.Context) ([]*model.SysRole, error)
	ListPage(ctx context.Context, name, key string, status int32, page, size int32) ([]*model.SysRole, error)
	Count(ctx context.Context, name, key string, status int32) (int32, error)
	Update(ctx context.Context, role *model.SysRole) error
	SelectUserMessageAndRole(ctx context.Context) error
}

type SysRoleUseCase struct {
	repo        SysRoleRepo
	log         *log.Helper
	casbinCase  *CasbinRuleUseCase
	userUseCase *SysUserUseCase
	apiRepo     ApisRepo
	tx          Transaction
}

func NewSysRoleUseCase(repo SysRoleRepo, api ApisRepo, logger log.Logger, casbin *CasbinRuleUseCase, userUseCase *SysUserUseCase, tx Transaction) *SysRoleUseCase {
	return &SysRoleUseCase{
		repo:        repo,
		log:         log.NewHelper(logger),
		casbinCase:  casbin,
		userUseCase: userUseCase,
		apiRepo:     api,
		tx:          tx,
	}
}

func (r *SysRoleUseCase) ListPage(ctx context.Context, roleName, roleKey string, status int32, page, size int32) ([]*model.SysRole, int32, error) {
	total, err := r.repo.Count(ctx, roleName, roleKey, status)
	if err != nil {
		return nil, 0, err
	}
	roleList, err := r.repo.ListPage(ctx, roleName, roleKey, status, page, size)
	return roleList, total, err
}

func (r *SysRoleUseCase) GetRole(ctx context.Context, id int64) (*model.SysRole, error) {
	return r.repo.FindByID(ctx, id)
}

// 当用户进行注册的时候会调用这个方法
func (r *SysRoleUseCase) CreateCasbinRole(ctx context.Context, casbinRole *model.CasbinRule) error {
	return r.casbinCase.CasbinRoleAddParent(ctx, casbinRole)
}

// 管理员创造用户
func (r *SysRoleUseCase) CreateRole(ctx context.Context, role *model.SysRole, apis []*v1.ApiBase) (*model.SysRole, error) {
	claim, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	role.CreateBy = claim.Nickname
	role.CreatedAt = time.Now()

	err = r.tx.Transaction(ctx, func(ctx context.Context) error {
		// 父级角色判断
		if role.ParentID != 0 {
			// 一级继承 我们系统目前不允许存在多级继承
			parent, err := r.repo.FindByID(ctx, role.ParentID)
			if err != nil || parent.ParentID != 0 || parent.Status == 2 {
				return constant.ErrRoleParent
			}
			// 添加权限
			if err := r.casbinCase.CasbinRoleAddParent(ctx, &model.CasbinRule{Ptype: "g", V0: role.RoleKey, V1: parent.RoleKey}); err != nil {
				return err
			}
		}

		if err := r.repo.Create(ctx, role); err != nil {
			return err
		}
		// 添加权限
		if len(apis) == 0 {
			return nil
		}
		if err := r.casbinCase.UpdateCasbin(ctx, role.RoleKey, apis); err != nil {
			return err
		}
		return nil
	})

	return role, err
}

func (r *SysRoleUseCase) UpdateRole(ctx context.Context, role *model.SysRole) (*model.SysRole, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	oldRole, err := r.repo.FindByID(ctx, role.Rid)
	if err != nil {
		return nil, err
	}
	oldRole.UpdateBy = claims.Nickname
	oldRole.UpdatedAt = time.Now()
	oldRole.RoleName = role.RoleName
	oldRole.RoleKey = role.RoleKey
	oldRole.Remark = role.Remark

	err = r.tx.Transaction(ctx, func(ctx context.Context) error {
		if oldRole.Rid == role.ParentID {
			// 父角色不能是自身
			return constant.ErrRoleParent
		}
		// 父角色还有父角色 不能继承
		if role.ParentID != 0 {
			parent, err := r.repo.FindByID(ctx, role.ParentID)
			if err != nil {
				return err
			}
			if parent.ParentID != 0 {
				return constant.ErrRoleParentNotExtend
			}
			// 父角色发生变化
			if oldRole.ParentID != role.ParentID {
				// 更新权限
				if err = r.casbinCase.CasbinRoleUpdate(ctx, &model.CasbinRule{
					Ptype: "g",
					V0:    role.RoleKey,
					V1:    parent.RoleKey,
				}, role.ParentID); err != nil {
					return err
				}
			}
		}

		// 更新Role
		if err = r.repo.Update(ctx, role); err != nil {
			return err
		}
		return nil
	})
	return role, err
}

func (r *SysRoleUseCase) ChangeRoleStatus(ctx context.Context, id int64, status int32) error {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	role, err := r.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	role.UpdateBy = claims.Nickname
	role.UpdatedAt = time.Now()
	role.Status = status

	return r.repo.Save(ctx, role)
}

func (r *SysRoleUseCase) ChangeDataScope(ctx context.Context, id int64) error {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	role, err := r.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	role.UpdateBy = claims.Nickname
	role.UpdatedAt = time.Now()
	return r.repo.Save(ctx, role)
}

func (r *SysRoleUseCase) DeleteRole(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	delList := make([]int64, 0)
	roleM := make(map[int64]*model.SysRole)

	for _, rid := range ids {
		//  查询角色下有没有用户
		userCount, err := r.userUseCase.userRepo.CountByRoleId(ctx, rid)
		if err != nil {
			return err
		}
		if userCount > 0 {
			r.log.Errorf("role: %d 存在用户无法删除", rid)
			// 返回一下错误提示
			return constant.ErrRoleBindAccount
		}
		delList = append(delList, rid)

		role, err := r.repo.FindByID(ctx, rid)
		if err != nil {
			return err
		}

		roleM[rid] = role
	}

	err := r.tx.Transaction(ctx, func(ctx context.Context) error {
		// 删除角色
		if err := r.repo.Delete(ctx, delList...); err != nil {
			return err
		}
		// 删除角色绑定api
		for _, roleID := range delList {
			if err := r.casbinCase.ClearCasbin(roleM[roleID].RoleKey); err != nil {
				log.Errorf("删除role:(%d)权限错误; %s", roleID, err.Error())
				continue
			}
		}
		return nil
	})

	return err
}

func (r *SysRoleUseCase) FindRoleByIDList(ctx context.Context, ids []int64) ([]*model.SysRole, error) {
	if len(ids) == 0 {
		return []*model.SysRole{}, nil
	}
	return r.repo.FindByIDList(ctx, ids...)
}

func (r *SysRoleUseCase) FindRoleAll(ctx context.Context) ([]*model.SysRole, error) {
	return r.repo.FindAll(ctx)
}
func (r *SysRoleUseCase) Test(ctx context.Context) error {
	err := r.repo.SelectUserMessageAndRole(ctx)
	return err
}

func (r *SysRoleUseCase) GetRoleApis(ctx context.Context, roleKey string) ([]*model.CasbinRule, error) {
	return r.casbinCase.GetCasbinApiByRoleKey(ctx, roleKey)
}

func (r *SysRoleUseCase) RoleApisDelete(ctx context.Context, condition SaveCondition) error {
	// 获取原始api信息
	apis, err := r.apiRepo.SelectApis(ctx, condition.Ids)
	if err != nil {
		return err
	}
	//获取所有api路径
	apiPath := make([]string, len(apis))
	for i, api := range apis {
		apiPath[i] = api.Path
	}
	return r.casbinCase.DeleteCasbinApiByRoleKey(ctx, condition.RoleKey, apiPath)
}

func (r *SysRoleUseCase) RoleApisSave(ctx context.Context, condition SaveCondition) error {
	// 获取原始api信息
	apis, err := r.apiRepo.SelectApis(ctx, condition.Ids)
	if err != nil {
		return err
	}
	//获取所有api路径
	apiPath := make([]*model.CasbinRule, len(apis))
	for i, api := range apis {
		apiPath[i] = &model.CasbinRule{
			Ptype: "p",
			V0:    condition.RoleKey,
			V1:    api.Path,
			V2:    api.Method,
		}
	}
	return r.casbinCase.SaveCasbinApiByRoleKey(ctx, condition.RoleKey, apiPath)
}
