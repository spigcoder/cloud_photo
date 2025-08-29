package data

import (
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	"time"

	"gorm.io/gen/field"

	"github.com/go-kratos/kratos/v2/log"
)

// 对于picture数据库的各种操作封装
type pictureRepo struct {
	data *Data
	log  *log.Helper
}

// NewPictureRepo .
func NewPictureRepo(data *Data, logger log.Logger) biz.PictureRepo {
	return &pictureRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (s *pictureRepo) Save(ctx context.Context, picture *model.Picture) (*model.Picture, error) {
	q := s.data.Query(ctx).Picture
	err := q.WithContext(ctx).Clauses().Where(q.Pid.Eq(picture.Pid)).Save(picture)
	return picture, err
}

// Delete . 如果库表中含有delete_at字段 则gorm自动实现软删除
func (s *pictureRepo) Delete(ctx context.Context, id int64) error {
	q := s.data.Query(ctx).Picture
	_, err := q.WithContext(ctx).Clauses().Where(q.Pid.Eq(id)).Delete()
	return err
}

func (s *pictureRepo) EditByID(ctx context.Context, picture *model.Picture) error {
	q := s.data.Query(ctx).Picture
	// updates 支持使用结构体去修改并且会忽略零值字段 update的话需要单个字段的修改
	_, err := q.WithContext(ctx).Clauses().Select().Where(q.Pid.Eq(picture.Pid)).UpdateColumns(picture)
	return err
}

func (s *pictureRepo) Create(ctx context.Context, g *model.Picture) (*model.Picture, error) {
	q := s.data.Query(ctx).Picture
	err := q.WithContext(ctx).Clauses().Create(g)
	return g, err
}
func (s *pictureRepo) Count(ctx context.Context, condition *biz.PictureListCondition) (int32, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx)
	if condition.PicSize != 0 {
		q = q.Where(m.PicSize.Eq(condition.PicSize))
	}
	if condition.PicWidth != 0 {
		q = q.Where(m.PicWidth.Eq(int32(condition.PicWidth)))
	}
	if condition.PicHeight != 0 {
		q = q.Where(m.PicHeight.Eq(int32(condition.PicHeight)))
	}
	if condition.PicScale != 0 {
		q = q.Where(m.PicScale.Eq(float64(condition.PicScale)))
	}
	if condition.PicFormat != "" {
		q = q.Where(m.PicFormat.Like(buildLikeValue(condition.PicFormat)))
	}
	if condition.PicName != "" {
		q = q.Where(m.PicName.Like(buildLikeValue(condition.PicName)))
	}
	if condition.Introduction != "" {
		q = q.Where(m.PicName.Like(buildLikeValue(condition.Introduction)))
	}
	if condition.Category != "" {
		q = q.Where(m.Category.Eq(condition.Category))
	}
	if condition.ReviewStatus != 0 {
		q = q.Where(m.ReviewStatus.Eq(condition.ReviewStatus))
	}
	if condition.SpaceId >= 0 {
		q = q.Where(m.SpaceID.Eq(condition.SpaceId))
	}
	if !condition.StartEditTime.IsZero() {
		q = q.Where(m.EditAt.Gte(condition.StartEditTime))
	}
	if !condition.EndEditTime.IsZero() {
		q = q.Where(m.EditAt.Lte(condition.EndEditTime))
	}
	// 模糊查询优化
	if condition.SearchText != "" {
		searchText := buildLikeValue(condition.SearchText)
		q = q.Where(
			m.PicName.Like(searchText)).
			Or(m.Introduction.Like(searchText))
	}

	// 标签数组查询优化
	if len(condition.Tags) > 0 {
		tagsJSON, err := json.Marshal(condition.Tags)
		if err != nil {
			return 0, err
		}
		q = q.Where(m.Tags.Like(buildLikeValue(string(tagsJSON))))
	}
	count, err := q.Count()
	return int32(count), err
}
func (s *pictureRepo) ListPage(ctx context.Context, condition *biz.PictureListCondition) ([]*model.Picture, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx)
	if condition.PicSize != 0 {
		q = q.Where(m.PicSize.Eq(condition.PicSize))
	}
	if condition.PicWidth != 0 {
		q = q.Where(m.PicWidth.Eq(int32(condition.PicWidth)))
	}
	if condition.PicHeight != 0 {
		q = q.Where(m.PicHeight.Eq(int32(condition.PicHeight)))
	}
	if condition.PicScale != 0 {
		q = q.Where(m.PicScale.Eq(float64(condition.PicScale)))
	}
	if condition.PicFormat != "" {
		q = q.Where(m.PicFormat.Like(buildLikeValue(condition.PicFormat)))
	}
	if condition.PicName != "" {
		q = q.Where(m.PicName.Like(buildLikeValue(condition.PicName)))
	}
	if condition.Introduction != "" {
		q = q.Where(m.PicName.Like(buildLikeValue(condition.Introduction)))
	}
	if condition.Category != "" {
		q = q.Where(m.Category.Eq(condition.Category))
	}

	if condition.ReviewStatus != 0 {
		q = q.Where(m.ReviewStatus.Eq(condition.ReviewStatus))
	}
	if condition.SpaceId >= 0 {
		q = q.Where(m.SpaceID.Eq(condition.SpaceId))
	}
	if !condition.StartEditTime.IsZero() {
		q = q.Where(m.EditAt.Gte(condition.StartEditTime))
	}
	if !condition.EndEditTime.IsZero() {
		q = q.Where(m.EditAt.Lte(condition.EndEditTime))
	}
	// 模糊查询优化
	if condition.SearchText != "" {
		searchText := buildLikeValue(condition.SearchText)
		q = q.Where(
			m.PicName.Like(searchText)).
			Or(m.Introduction.Like(searchText))
	}

	// 标签数组查询优化
	if len(condition.Tags) > 0 {
		for _, tag := range condition.Tags {
			q = q.Where(m.Tags.Like(buildLikeValue(`"` + tag + `"`)))
		}
	}
	q = q.Order(m.ID.Desc())
	limit, offset := pkg.ConvertPageSize(condition.Page, condition.Size)
	return q.Limit(limit).Offset(offset).Find()
}

func (s *pictureRepo) ListPageCache(ctx context.Context, key string) ([]*model.Picture, error) {
	picture := s.data.rdb.Get(ctx, key).Val()
	if picture != "" {
		var pictures []*model.Picture
		err := json.Unmarshal([]byte(picture), &pictures)
		s.log.Infof("ListPageCache err:%s", err)
		return pictures, err
	}
	return nil, nil
}

func (s *pictureRepo) ClearCacheByPattern(ctx context.Context, pattern string) error {
	keys, err := s.data.rdb.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return s.data.rdb.Del(ctx, keys...).Err()
	}
	return nil
}

func (s *pictureRepo) SetCache(ctx context.Context, key, pictures string) error {
	return s.data.rdb.Set(ctx, key, pictures, time.Minute*5).Err()
}

func (s *pictureRepo) UpdateById(ctx context.Context, picture *model.Picture) error {
	q := s.data.Query(ctx).Picture
	_, err := q.WithContext(ctx).Select().Where(q.Pid.Eq(picture.Pid)).Updates(picture)
	return err
}
func (s *pictureRepo) FindById(ctx context.Context, pid int64) (*model.Picture, error) {
	q := s.data.Query(ctx).Picture
	return q.WithContext(ctx).Select().Where(q.Pid.Eq(pid)).First()
}

func (s *pictureRepo) UpdateReview(ctx context.Context, picture *model.Picture) error {
	q := s.data.Query(ctx).Picture
	_, err := q.WithContext(ctx).Select(q.ReviewStatus, q.ReviewerID, q.ReviewMessage, q.ReviewAt).Where(q.Pid.Eq(picture.Pid)).Updates(picture)
	return err
}

func (s *pictureRepo) FindAll(ctx context.Context, condition *biz.PictureListCondition) ([]*model.Picture, error) {
	q := s.data.Query(ctx).Picture
	return q.WithContext(ctx).Clauses().Where(q.SpaceID.Eq(condition.SpaceId)).Find()
}

func (s *pictureRepo) FindList(ctx context.Context, ids []int64, condition *biz.PictureListCondition) ([]*model.Picture, error) {
	q := s.data.Query(ctx).Picture
	return q.WithContext(ctx).Clauses().Select(q.Category, q.Tags, q.Pid, q.SpaceID, q.PicName).Where(q.Pid.In(ids...), q.SpaceID.Eq(condition.SpaceId)).Find()
}

func (s *pictureRepo) EditList(ctx context.Context, ids []int64, picture *model.Picture) error {
	q := s.data.Query(ctx).Picture
	_, err := q.WithContext(ctx).Clauses().Select(q.PicName, q.Category, q.Tags).Where(q.Pid.In(ids...)).Updates(picture)
	return err
}

func (s *pictureRepo) SpaceUsageAllOrPublic(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*biz.SpaceUsageCondition, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx).Select(m.Category, m.PicSize.Sum().As("totalSize")).Group(m.Category)
	var spaceUsage []*biz.SpaceUsageCondition
	if queryAll {
		if err := q.Scan(&spaceUsage); err != nil {
			return nil, err
		}
	} else if queryPublic {
		if err := q.Where(m.SpaceID.Eq(0)).Scan(&spaceUsage); err != nil {
			return nil, err
		}
	} else if spaceId != 0 {
		if err := q.Where(m.SpaceID.Eq(spaceId)).Scan(&spaceUsage); err != nil {
			return nil, err
		}
	} else {
		return nil, constant.ErrNotFoundEffect
	}
	for _, space := range spaceUsage {
		if space.Category == "" {
			space.Category = "未分类"
		}
	}
	return spaceUsage, nil
}

func (s *pictureRepo) SpaceUsageCategory(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*biz.SpaceCategoryCondition, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx).Select(m.Category.As("category"), m.PicSize.Sum().As("totalSize"), m.ID.Count().As("count")).Group(m.Category)
	var spaceCategory []*biz.SpaceCategoryCondition
	if queryAll {
		if err := q.Scan(&spaceCategory); err != nil {
			return nil, err
		}
	} else if queryPublic {
		if err := q.Where(m.SpaceID.Eq(0)).Scan(&spaceCategory); err != nil {
			return nil, err
		}
	} else if spaceId != 0 {
		if err := q.Where(m.SpaceID.Eq(spaceId)).Scan(&spaceCategory); err != nil {
			return nil, err
		}
	} else {
		return nil, constant.ErrNotFoundEffect
	}
	return spaceCategory, nil
}

func (s *pictureRepo) SpaceUsageTags(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*biz.SpaceTagsCondition, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx).Select(m.Tags.Count().As("count"), m.Tags).Group(m.Tags)
	var spaceTags []*biz.SpaceTagsCondition
	if queryAll {
		if err := q.Scan(&spaceTags); err != nil {
			return nil, err
		}
	} else if queryPublic {
		if err := q.Where(m.SpaceID.Eq(0)).Scan(&spaceTags); err != nil {
			return nil, err
		}
	} else if spaceId != 0 {
		if err := q.Where(m.SpaceID.Eq(spaceId)).Scan(&spaceTags); err != nil {
			return nil, err
		}
	} else {
		return nil, constant.ErrNotFoundEffect
	}
	return spaceTags, nil
}

func (s *pictureRepo) SpacePictureSizeAnalyze(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]int32, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx).Select(m.PicSize)
	var space []int32
	if queryAll {
		if err := q.Scan(&space); err != nil {
			return nil, err
		}
	} else if queryPublic {
		if err := q.Where(m.SpaceID.Eq(0)).Scan(&space); err != nil {
			return nil, err
		}
	} else if spaceId != 0 {
		if err := q.Where(m.SpaceID.Eq(spaceId)).Scan(&space); err != nil {
			return nil, err
		}
	} else {
		return nil, constant.ErrNotFoundEffect
	}
	return space, nil
}

func (s *pictureRepo) SpacePictureUserAnalyze(ctx context.Context, queryAll bool, queryPublic bool, userid int64, timeDimension string) ([]*biz.SpaceAnalyzeUserCondition, error) {
	m := s.data.Query(ctx).Picture
	q := m.WithContext(ctx)
	var spaceUser []*biz.SpaceAnalyzeUserCondition
	period := field.NewField("", "period")
	switch timeDimension {
	case "day":
		q = q.Select(m.CreatedAt.DateFormat("%Y-%m-%d").As("period"), m.ID.Count().As("count")).
			Group(period).
			Order(period.Desc())
	case "week":
		tx := s.data.db.Model(&model.Picture{}).WithContext(ctx).Select("YEARWEEK(picture.created_at) as period,count(picture.id) as count").
			Group("period").Order("period desc")
		if queryAll {
			tx = tx.Scan(&spaceUser)
		} else if queryPublic {
			tx = tx.Where(m.SpaceID.Eq(0)).Scan(&spaceUser)
		} else if userid != 0 {
			tx = tx.Where(m.UserID.Eq(userid)).Scan(&spaceUser)
		} else {
			return nil, constant.ErrNotFoundEffect
		}
		if tx.Error != nil {
			return nil, tx.Error
		}
		return spaceUser, nil
	case "month":
		q = q.Select(m.CreatedAt.DateFormat("%Y-%m").As("period"), m.ID.Count().As("count")).
			Group(period).
			Order(period.Desc())
	default:
		return nil, constant.ErrNotFoundEffect
	}
	if queryAll {
		if err := q.Scan(&spaceUser); err != nil {
			return nil, err
		}
	} else if queryPublic {
		if err := q.Where(m.SpaceID.Eq(0)).Scan(&spaceUser); err != nil {
			return nil, err
		}
	} else if userid != 0 {
		if err := q.Where(m.UserID.Eq(userid)).Scan(&spaceUser); err != nil {
			return nil, err
		}
	} else {
		return nil, constant.ErrNotFoundEffect
	}
	return spaceUser, nil
}
