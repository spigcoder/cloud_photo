package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	dataModel "dream_cloud_chart/internal/data/dal/model"

	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/go-kratos/kratos/v2/log"
)

type CasbinRuleRepo interface {
	// GetModel returns the model of casbin.
	GetModel() model.Model

	// GetAdapter returns the adapter of casbin.
	GetAdapter() persist.Adapter

	// UpdateCasbin 全量更新指定角色的权限策略
	UpdateCasbin(ctx context.Context, roleKey string, p [][]string) error

	// ClearCasbin 清除casbin规则
	ClearCasbin(v int, p ...string) error

	// UpdateCasbinApi 更新casbin规则  更新到数据库
	UpdateCasbinApi(ctx context.Context, oldPath string, newPath string, oldMethod string, newMethod string) error

	// GetPolicyPathByRoleId 根据角色ID获取casbin规则
	GetPolicyPathByRoleId(roleKey string) ([][]string, error)

	// database
	GetCasbinApiByRoleKey(ctx context.Context, roleKey string) ([]*dataModel.CasbinRule, error)

	DeleteCasbinApiByRoleKeyAndPath(ctx context.Context, roleKey string, path []string) error

	// SaveCasbinApiByRoleKeyAndPath 保存casbin规则
	SaveCasbinApiByRoleKeyAndPath(ctx context.Context, roleKey string, path []*dataModel.CasbinRule) error

	// CasbinRuleDelete 清除指定casbin规则
	CasbinRuleDelete(ctx context.Context, path, method string) error
	CasbinRuleAll(ctx context.Context, roleKey string) error
	CasbinRuleAddParent(ctx context.Context, role *dataModel.CasbinRule) error
	CasbinRoleUpdate(ctx context.Context, role *dataModel.CasbinRule) error
}

type CasbinRuleUseCase struct {
	repo CasbinRuleRepo
	log  *log.Helper
}

func NewCasbinRuleUseCase(repo CasbinRuleRepo, logger log.Logger) *CasbinRuleUseCase {
	return &CasbinRuleUseCase{repo: repo, log: log.NewHelper(logger)}
}

// UpdateCasbin 更新casbin规则
func (c *CasbinRuleUseCase) UpdateCasbin(ctx context.Context, roleKey string, apis []*v1.ApiBase) error {
	var rules [][]string
	for _, api := range apis {
		rules = append(rules, []string{roleKey, api.Path, api.Method})
	}
	return c.repo.UpdateCasbin(ctx, roleKey, rules)
}

// GetPolicyPathByRoleId 根据角色ID获取casbin规则
func (c *CasbinRuleUseCase) GetPolicyPathByRoleId(roleKey string) ([][]string, error) {
	return c.repo.GetPolicyPathByRoleId(roleKey)
}

// ClearCasbin 清除casbin规则
func (c *CasbinRuleUseCase) ClearCasbin(roleKey string) error {
	return c.repo.ClearCasbin(0, roleKey)
}

// GetCasbinApiByRoleKey 根据角色名来获取casbin规则
func (c *CasbinRuleUseCase) GetCasbinApiByRoleKey(ctx context.Context, roleKey string) ([]*dataModel.CasbinRule, error) {
	return c.repo.GetCasbinApiByRoleKey(ctx, roleKey)
}

// DeleteCasbinApiByRoleKey 通过key和path删除casbin规则
func (c *CasbinRuleUseCase) DeleteCasbinApiByRoleKey(ctx context.Context, roleKey string, paths []string) error {
	return c.repo.DeleteCasbinApiByRoleKeyAndPath(ctx, roleKey, paths)
}

// SaveCasbinApiByRoleKey 通过key和path保存casbin规则
func (c *CasbinRuleUseCase) SaveCasbinApiByRoleKey(ctx context.Context, roleKey string, paths []*dataModel.CasbinRule) error {
	return c.repo.SaveCasbinApiByRoleKeyAndPath(ctx, roleKey, paths)
}

// CasbinRuleDelete 批量删除casbin规则
func (c *CasbinRuleUseCase) CasbinRuleDelete(ctx context.Context, path, method string) error {
	return c.repo.CasbinRuleDelete(ctx, path, method)
}

// CasbinRoleAddParent 为角色添加继承
func (c *CasbinRuleUseCase) CasbinRoleAddParent(ctx context.Context, role *dataModel.CasbinRule) error {
	return c.repo.CasbinRuleAddParent(ctx, role)
}

// CasbinRoleUpdate 角色更新后更新casbin规则 (调用此处代码前提是更新后的角色有父角色)
func (c *CasbinRuleUseCase) CasbinRoleUpdate(ctx context.Context, role *dataModel.CasbinRule, parentId int64) error {
	// 清除原角色所有的权限
	if err := c.repo.CasbinRuleAll(ctx, role.Ptype); err != nil {
		return err
	}
	// 更新后删除了父角色 不用再继续保存新的casbin规则
	if parentId == 0 {
		return nil
	}
	// 保存新角色
	return c.repo.CasbinRoleUpdate(ctx, role)
}
