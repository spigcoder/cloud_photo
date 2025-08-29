package data

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"

	"github.com/go-kratos/kratos/v2/log"
)

//

type spaceRepo struct {
	data *Data
	log  *log.Helper
}

// NewSpaceRepo .
func NewSpaceRepo(data *Data, logger log.Logger) biz.SpaceRepo {
	return &spaceRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (s *spaceRepo) Create(ctx context.Context, space *model.Space) error {
	q := s.data.Query(ctx).Space
	return q.WithContext(ctx).Clauses().Create(space)
}

func (s *spaceRepo) UpdateById(ctx context.Context, space *model.Space) error {
	q := s.data.Query(ctx).Space
	_, err := q.WithContext(ctx).Clauses().Where(q.ID.Eq(space.ID)).Updates(space)
	return err
}

func (s *spaceRepo) FindById(ctx context.Context, i int64) (*model.Space, error) {
	q := s.data.Query(ctx).Space
	return q.WithContext(ctx).Clauses().Where(q.ID.Eq(i)).First()
}

// UserFindById 仅限用户使用
func (s *spaceRepo) UserFindById(ctx context.Context, condition *biz.SpaceCondition) (*model.Space, error) {
	q := s.data.Query(ctx).Space
	return q.WithContext(ctx).Clauses().Where(q.ID.Eq(condition.Id)).First()
}

func (s *spaceRepo) UserFindByUserId(ctx context.Context, condition *biz.SpaceCondition) (*model.Space, error) {
	q := s.data.Query(ctx).Space
	return q.WithContext(ctx).Clauses().Where(q.UserID.Eq(condition.UserID), q.SpaceType.Eq(condition.SpaceType)).First()
}

func (s *spaceRepo) Count(ctx context.Context, condition *biz.SpaceCondition) (int64, error) {
	m := s.data.Query(ctx).Space
	q := m.WithContext(ctx)
	if condition.SpaceLevel != 0 {
		q = q.Where(m.SpaceLevel.Eq(condition.SpaceLevel))
	}
	if condition.UserID != 0 {
		q = q.Where(m.UserID.Eq(condition.UserID))
	}
	if condition.Id != 0 {
		q = q.Where(m.ID.Like(condition.Id))
	}
	if condition.SpaceName != "" {
		q = q.Where(m.SpaceName.Like(buildLikeValue(condition.SpaceName)))
	}
	return q.Count()
}

func (s *spaceRepo) ListPage(ctx context.Context, condition *biz.SpaceCondition) ([]*model.Space, error) {
	m := s.data.Query(ctx).Space
	q := m.WithContext(ctx)
	if condition.SpaceLevel != 0 {
		q = q.Where(m.SpaceLevel.Eq(condition.SpaceLevel))
	}
	if condition.UserID != 0 {
		q = q.Where(m.UserID.Eq(condition.UserID))
	}
	if condition.Id != 0 {
		q = q.Where(m.ID.Like(condition.Id))
	}
	if condition.SpaceName != "" {
		q = q.Where(m.SpaceName.Like(buildLikeValue(condition.SpaceName)))
	}
	limit, offset := pkg.ConvertPageSize(condition.Page, condition.Size)
	return q.Limit(limit).Offset(offset).Find()
}

func (s *spaceRepo) ListPageWithUser(ctx context.Context, condition *biz.SpaceCondition) ([]*v1.SpaceAndUserData, error) {
	m := s.data.Query(ctx).Space
	u := s.data.Query(ctx).SysUser
	q := m.WithContext(ctx)
	if condition.SpaceLevel != 0 {
		q = q.Where(m.SpaceLevel.Eq(condition.SpaceLevel))
	}
	if condition.UserID != 0 {
		q = q.Where(m.UserID.Eq(condition.UserID))
	}
	if condition.Id != 0 {
		q = q.Where(m.ID.Like(condition.Id))
	}
	if condition.SpaceName != "" {
		q = q.Where(m.SpaceName.Like(buildLikeValue(condition.SpaceName)))
	}
	limit, offset := pkg.ConvertPageSize(condition.Page, condition.Size)
	var space []*v1.SpaceAndUserData
	err := q.Select(m.ALL, u.UID, u.Username, u.Avatar, u.Status, u.NickName).Join(u, m.UserID.EqCol(u.UID)).Limit(limit).Offset(offset).Scan(&space)
	return space, err
}

func (s *spaceRepo) Delete(ctx context.Context, id int64) error {
	q := s.data.Query(ctx).Space
	_, err := q.WithContext(ctx).Clauses().Where(q.ID.Eq(id)).Delete()
	return err
}

func (s *spaceRepo) FindUserSpaceExits(ctx context.Context, userId int64, spaceType int32) (bool, error) {
	q := s.data.Query(ctx).Space
	count, err := q.WithContext(ctx).Clauses().Where(q.UserID.Eq(userId), q.SpaceType.Eq(spaceType)).Count()
	if err != nil {
		return false, nil
	}
	return count > 0, err
}

// UpdateCapacity  更新图片同步更新空间
func (s *spaceRepo) UpdateCapacity(ctx context.Context, space *model.Space) error {
	q := s.data.Query(ctx).Space
	_, err := q.WithContext(ctx).Clauses().Select(q.TotalCount, q.TotalSize).Where(q.ID.Eq(space.ID),
		q.TotalCount.Add(space.TotalCount),
		q.TotalSize.Add(space.TotalSize)).Updates(space)
	return err
}

func (s *spaceRepo) FindRank(ctx context.Context, topN int32) ([]*model.Space, error) {
	q := s.data.Query(ctx).Space
	return q.WithContext(ctx).Select(q.ID, q.SpaceName, q.UserID, q.TotalSize).Order(q.TotalSize.Desc()).Limit(int(topN)).Find()
}
