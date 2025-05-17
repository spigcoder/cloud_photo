package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"
	"errors"

	"github.com/go-kratos/kratos/v2/log"
)

type sysUserRepo struct {
	data *Data
	log  *log.Helper
}

// NewSysUserRepo .
func NewSysUserRepo(data *Data, logger log.Logger) biz.SysUserRepo {
	return &sysUserRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (s *sysUserRepo) Save(ctx context.Context, user *model.SysUser) (*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	err := q.WithContext(ctx).Clauses().Where(q.RoleID.Eq(user.RoleID)).Save(user)
	return user, err
}

// Delete . 如果库表中含有delete_at字段 则gorm自动实现软删除
func (s *sysUserRepo) Delete(ctx context.Context, id int64) error {
	q := s.data.Query(ctx).SysUser
	_, err := q.WithContext(ctx).Clauses().Where(q.UID.Eq(id)).Delete()
	return err
}

func (s *sysUserRepo) UpdateByID(ctx context.Context, id int64, user *model.SysUser) error {
	if id == 0 {
		return errors.New("user can not update without id")
	}
	q := s.data.Query(ctx).SysUser
	// updates 支持使用结构体去修改 update的话需要单个字段的修改
	_, err := q.WithContext(ctx).Select(q.Avatar, q.NickName).Where(q.UID.Eq(id)).Updates(user)
	return err
}

func (s *sysUserRepo) Create(ctx context.Context, g *model.SysUser) (*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	err := q.WithContext(ctx).Clauses().Create(g)
	return g, err
}

func (s *sysUserRepo) FindByUsername(ctx context.Context, username string) (*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	return q.WithContext(ctx).Where(q.Username.Eq(username)).First()
}

func (s *sysUserRepo) FindByID(ctx context.Context, id int64) (*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	// 返回第一条数据
	return q.WithContext(ctx).Where(q.UID.Eq(id)).First()
}

func (s *sysUserRepo) ListPage(ctx context.Context, page, size int32, condition biz.UserListCondition) ([]*model.SysUser, error) {
	m := s.data.Query(ctx).SysUser
	q := m.WithContext(ctx)
	if condition.Status != 0 {
		q = q.Where(m.Status.Eq(condition.Status))
	}
	if condition.UserName != "" {
		q = q.Where(m.Username.Like("%" + condition.UserName + "%"))
	}
	if condition.RoleId != 0 {
		q = q.Where(m.RoleID.Eq(int64(condition.RoleId)))
	}
	limit, offset := pkg.ConvertPageSize(page, size)
	return q.Limit(limit).Offset(offset).Find()
}

func (s *sysUserRepo) Count(ctx context.Context, condition biz.UserListCondition) (int32, error) {
	m := s.data.Query(ctx).SysUser
	q := m.WithContext(ctx)
	if condition.Status != 0 {
		q = q.Where(m.Status.Eq(condition.Status))
	}
	if condition.UserName != "" {
		q = q.Where(m.Username.Like("%" + condition.UserName + "%"))
	}
	if condition.RoleId != 0 {
		q = q.Where(m.RoleID.Eq(int64(condition.RoleId)))
	}
	count, err := q.Count()
	return int32(count), err
}

func (s *sysUserRepo) CountByRoleId(ctx context.Context, roleId int64) (int64, error) {
	q := s.data.Query(ctx).SysUser
	return q.WithContext(ctx).Where(q.RoleID.Eq(roleId)).Count()
}

func (s *sysUserRepo) FindAll(ctx context.Context) ([]*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	return q.WithContext(ctx).Find()
}

func (s *sysUserRepo) FindDelete(ctx context.Context) ([]*model.SysUser, error) {
	q := s.data.Query(ctx).SysUser
	return q.WithContext(ctx).Unscoped().Find()
}
