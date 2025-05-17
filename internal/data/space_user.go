package data

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"

	"github.com/go-kratos/kratos/v2/log"
)

type spaceUserRepo struct {
	data *Data
	log  *log.Helper
}

// NewSpaceUserRepo .
func NewSpaceUserRepo(data *Data, logger log.Logger) biz.SpaceUserRepo {
	return &spaceUserRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (s *spaceUserRepo) SpaceUserFind(ctx context.Context, condition *biz.SpaceUserCondition) (*model.SpaceUser, error) {
	m := s.data.query.SpaceUser
	q := m.WithContext(ctx)
	if condition.UserId != 0 {
		q = q.Where(m.UserID.Eq(condition.UserId))
	}
	if condition.SpaceId != 0 {
		q = q.Where(m.SpaceID.Eq(condition.SpaceId))
	}
	return q.First()
}

func (s *spaceUserRepo) SpaceUserCreate(ctx context.Context, spaceUser *model.SpaceUser) error {
	q := s.data.query.SpaceUser
	return q.WithContext(ctx).Create(spaceUser)
}

func (s *spaceUserRepo) SpaceUserUpdate(ctx context.Context, spaceUser *model.SpaceUser) error {
	q := s.data.query.SpaceUser
	_, err := q.WithContext(ctx).Select(q.SpaceRole, q.SpaceID, q.UserID, q.EditAt).Where(q.SpaceID.Eq(spaceUser.SpaceID), q.UserID.Eq(spaceUser.UserID)).Updates(spaceUser)
	return err
}

func (s *spaceUserRepo) SpaceUserQuery(ctx context.Context, condition *biz.SpaceUserCondition) ([]*v1.SpaceUserAndSysUserScan, error) {
	m := s.data.Query(ctx).SpaceUser
	u := s.data.Query(ctx).SysUser
	q := m.WithContext(ctx)
	if condition.Id != 0 {
		q = q.Where(m.ID.Eq(condition.Id))
	}
	if condition.SpaceRole != "" {
		q = q.Where(m.SpaceRole.Eq(condition.SpaceRole))
	}
	if condition.UserId != 0 {
		q = q.Where(m.UserID.Eq(condition.UserId))
	}
	var record []*v1.SpaceUserAndSysUserScan
	if err := q.Select(m.ID, m.SpaceID, m.SpaceRole, m.UserID, m.CreatedAt, m.EditAt, u.UID, u.Username, u.Avatar).Join(u, u.UID.EqCol(m.UserID), m.SpaceID.Eq(condition.SpaceId)).Scan(&record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *spaceUserRepo) SpaceUserDelete(ctx context.Context, id int64) error {
	q := s.data.Query(ctx).SpaceUser
	_, err := q.WithContext(ctx).Where(q.ID.Eq(id)).Delete()
	return err
}

func (s *spaceUserRepo) SpaceUserRoleGetById(ctx context.Context, id, spaceId int64) (*model.SpaceUser, error) {
	q := s.data.Query(ctx).SpaceUser
	return q.WithContext(ctx).Where(q.UserID.Eq(id), q.SpaceID.Eq(spaceId)).First()
}

func (s *spaceUserRepo) SpaceUserRoleListMy(ctx context.Context, id int64) ([]*v1.SpaceUserListData, error) {
	space := s.data.Query(ctx).Space
	q := s.data.Query(ctx).SpaceUser
	var spaceUsers []*v1.SpaceUserListData
	err := q.WithContext(ctx).Select(q.SpaceID, q.SpaceRole, space.SpaceName).Join(space, q.UserID.Eq(id), space.ID.EqCol(q.SpaceID)).Scan(&spaceUsers)
	if err != nil {
		return nil, err
	}
	return spaceUsers, nil
}
func (s *spaceUserRepo) SpaceUserDeleteUser(ctx context.Context, spaceUser *model.SpaceUser) error {
	q := s.data.Query(ctx).SpaceUser
	_, err := q.WithContext(ctx).Where(q.UserID.Eq(spaceUser.UserID), q.SpaceID.Eq(spaceUser.SpaceID)).Delete()
	return err
}
