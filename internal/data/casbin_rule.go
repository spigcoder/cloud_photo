package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	dataModel "dream_cloud_chart/internal/data/dal/model"
	"errors"
	"path/filepath"
	"runtime"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type casbinRuleRepo struct {
	data           *Data
	log            *log.Helper
	syncedEnforcer *casbin.SyncedEnforcer

	ModelPath string
}

// NewCasbinRuleRepo 创建一个新的 Casbin 规则存储库。
func NewCasbinRuleRepo(data *Data, db *gorm.DB, conf *conf.Casbin, logger log.Logger) (biz.CasbinRuleRepo, func()) {
	//  GORM 适配器 将 Casbin 规则存储到数据库
	adapter, err := gormadapter.NewAdapterByDB(db) // 不传入data.db 是因为不能使用多个连接来操作数据库
	if err != nil {
		// 如果创建适配器失败，抛出 panic。
		panic("新建权限适配器失败1:\n" + err.Error())
	}
	// filename是获取当前文件的路径，然后通过Join操作，得到配置文件的路径，这样的代码在别人的机器上依然可以运行
	_, filename, _, _ := runtime.Caller(0)
	configPath := filepath.Join(filepath.Dir(filename), conf.Path)

	// 创建同步执行器 支持并发的策略执行
	syncedEnforcer, err := casbin.NewSyncedEnforcer(configPath, adapter)
	
	if err != nil {
		// 如果创建同步执法者失败，抛出 panic。
		panic("新建权限适配器失败2:\n" + err.Error())
	}

	// 策略加载 从配置文件初始化规则
	if err := syncedEnforcer.LoadPolicy(); err != nil {
		// 如果加载策略失败，抛出 panic。
		panic("新建权限适配器失败3:\n" + err.Error())
	}

	// 返回新的 Casbin 规则存储库对象。
	return &casbinRuleRepo{
			data:           data,
			log:            log.NewHelper(logger),
			syncedEnforcer: syncedEnforcer,
			ModelPath:      conf.Path,
		}, func() {
			err := adapter.Close()
			if err != nil {
				log.Fatalf("close casbin adapter error%s", err)
			}
		}
}

// UpdateCasbin 全量更新指定角色的权限策略
// RoleKey = v0
// Path = v1
// Method = v2
func (c *casbinRuleRepo) UpdateCasbin(ctx context.Context, roleKey string, rules [][]string) error {
	// 清除指定角色策略
	if err := c.ClearCasbin(0, roleKey); err != nil {
		return err
	}
	// 重载策略
	_ = c.syncedEnforcer.LoadPolicy()
	// 添加新的策略
	success, err := c.syncedEnforcer.AddPolicies(rules)
	if err != nil {
		return err
	}
	if !success {
		return errors.New("存在相同api,添加失败,请联系管理员")
	}
	// 持久化策略 保存到自己设置的存储器中 数据库或者文件
	_ = c.syncedEnforcer.SavePolicy()
	return nil
}

// UpdateCasbinApi 更新casbin规则 更新到数据库
func (c *casbinRuleRepo) UpdateCasbinApi(ctx context.Context, oldPath string, newPath string, oldMethod string, newMethod string) error {
	q := c.data.Query(ctx).CasbinRule
	_, err := q.WithContext(ctx).Where(q.V1.Eq(oldPath), q.V2.Eq(oldMethod)).UpdateColumns(map[string]any{
		"v1": newPath,
		"v2": newMethod,
	})
	return err
}

// GetPolicyPathByRoleId 根据角色ID获取casbin规则
func (c *casbinRuleRepo) GetPolicyPathByRoleId(roleKey string) ([][]string, error) {
	// 从索引0开始匹配
	return c.syncedEnforcer.GetFilteredPolicy(0, roleKey)
}

// ClearCasbin 清除casbin规则
func (c *casbinRuleRepo) ClearCasbin(v int, p ...string) error {
	_, err := c.syncedEnforcer.RemoveFilteredPolicy(v, p...)
	return err
}

// GetModel 获取casbin模型
func (c *casbinRuleRepo) GetModel() model.Model {
	return c.syncedEnforcer.GetModel()
}

// GetAdapter 获取casbin适配器 适配器负责策略规则的 加载（LoadPolicy）和 保存（SavePolicy）
func (c *casbinRuleRepo) GetAdapter() persist.Adapter {
	return c.syncedEnforcer.GetAdapter()
}

func (c *casbinRuleRepo) GetCasbinApiByRoleKey(ctx context.Context, roleKey string) ([]*dataModel.CasbinRule, error) {
	q := c.data.Query(ctx).CasbinRule
	return q.WithContext(ctx).Where(q.V0.Eq(roleKey)).Find()
}

func (c *casbinRuleRepo) DeleteCasbinApiByRoleKeyAndPath(ctx context.Context, roleKey string, path []string) error {
	q := c.data.Query(ctx).CasbinRule
	_, err := q.WithContext(ctx).Clauses().Where(q.V0.Eq(roleKey), q.V1.In(path...)).Delete()
	return err
}

func (c *casbinRuleRepo) SaveCasbinApiByRoleKeyAndPath(ctx context.Context, roleKey string, path []*dataModel.CasbinRule) error {
	q := c.data.Query(ctx).CasbinRule
	paths := make([]string, len(path))
	for i, rule := range path {
		paths[i] = rule.V1
	}
	return q.WithContext(ctx).Clauses().Where(q.V0.Eq(roleKey)).Save(path...)
}

func (c *casbinRuleRepo) CasbinRuleDelete(ctx context.Context, path, method string) error {
	q := c.data.Query(ctx).CasbinRule
	_, err := q.WithContext(ctx).Clauses().Where(q.V1.Eq(path), q.V2.Eq(method)).Delete()
	return err
}

// CasbinRuleAddParent 为角色添加父角色
func (c *casbinRuleRepo) CasbinRuleAddParent(ctx context.Context, role *dataModel.CasbinRule) error {
	q := c.data.Query(ctx).CasbinRule
	return q.WithContext(ctx).Clauses().Where().Create(role)
}

// CasbinRoleUpdate 更新角色
func (c *casbinRuleRepo) CasbinRoleUpdate(ctx context.Context, role *dataModel.CasbinRule) error {
	q := c.data.Query(ctx).CasbinRule
	return q.WithContext(ctx).Clauses().Where().Create(role)
}
func (c *casbinRuleRepo) CasbinRuleAll(ctx context.Context, roleKey string) error {
	q := c.data.Query(ctx).CasbinRule
	_, err := q.WithContext(ctx).Clauses().Where(q.Ptype.Eq(roleKey)).Delete()
	return err
}
