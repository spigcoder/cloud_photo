package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"

	"github.com/go-kratos/kratos/v2/log"
)

type apisRepo struct {
	data *Data
	log  *log.Helper
}

// NewApisRepo .
func NewApisRepo(data *Data, logger log.Logger) biz.ApisRepo {
	return &apisRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (a *apisRepo) SaveApis(ctx context.Context, apis []*model.SysAPI) error {
	q := a.data.Query(ctx).SysAPI
	return q.WithContext(ctx).Clauses().Select(q.APIGroup, q.Description, q.UpdatedAt, q.Path, q.Method, q.CreatedAt).Save(apis...) // 批量插入 每批插入20条数据
}
func (a *apisRepo) Count(ctx context.Context, condition *biz.ApisListCondition) (int32, error) {
	m := a.data.Query(ctx).SysAPI
	q := m.WithContext(ctx)
	if condition.Group != "" {
		q = q.Where(m.APIGroup.Eq(condition.Group))
	}
	count, err := q.Count()
	return int32(count), err
}

func (a *apisRepo) ListPage(ctx context.Context, condition *biz.ApisListCondition) ([]*model.SysAPI, error) {
	m := a.data.Query(ctx).SysAPI
	q := m.WithContext(ctx)
	if condition.Group != "" {
		q = q.Where(m.APIGroup.Eq(condition.Group))
	}
	limit, offset := pkg.ConvertPageSize(condition.Page, condition.Size)
	return q.Limit(limit).Offset(offset).Find()
}
func (a *apisRepo) ListGroup(ctx context.Context) ([]*model.SysAPI, error) {
	q := a.data.Query(ctx).SysAPI
	// Distinct去重
	return q.WithContext(ctx).Distinct(q.APIGroup).Find()
}
func (a *apisRepo) SelectApis(ctx context.Context, ids []int64) ([]*model.SysAPI, error) {
	q := a.data.Query(ctx).SysAPI
	// Distinct去重
	return q.WithContext(ctx).Clauses().Where(q.ID.In(ids...)).Find()
}
func (a *apisRepo) ApisFindAll(ctx context.Context) ([]*model.SysAPI, error) {
	m := a.data.Query(ctx).SysAPI
	return m.WithContext(ctx).Find()
}
