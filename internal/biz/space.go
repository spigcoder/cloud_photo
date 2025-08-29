package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	"dream_cloud_chart/pkg/common/constant"
	"strconv"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// space内容的具体实现
type SpaceCondition struct {
	SpaceName  string
	UserID     int64
	Id         int64
	SpaceLevel int32
	Page       int32
	Size       int32
	SpaceType  int32
}

type SpaceUsageCondition struct {
	Category  string `json:"category"`
	TotalSize int64  `json:"totalSize" gorm:"column:totalSize" `
}

type SpaceCategoryCondition struct {
	Category  string `json:"category"`
	TotalSize int64  `json:"totalSize" gorm:"column:totalSize"`
	Count     int64  `json:"count"`
}

type SpaceTagsCondition struct {
	Tags  string `json:"Tags" gorm:"column:tags"`
	Count int64  `json:"count"`
}

type SpaceAnalyzeCondition struct {
	SizeRange string `json:"sizeRange" gorm:"column:size_range"`
	Count     int64  `json:"count"`
}
type SpaceAnalyzeUserCondition struct {
	Period string `json:"period" gorm:"column:period"`
	Count  int64  `json:"count" gorm:"column:count"`
}
type SpaceRepo interface {
	Create(context.Context, *model.Space) error
	UpdateById(context.Context, *model.Space) error
	UpdateCapacity(context.Context, *model.Space) error
	FindById(context.Context, int64) (*model.Space, error)
	FindRank(context.Context, int32) ([]*model.Space, error)
	UserFindById(context.Context, *SpaceCondition) (*model.Space, error)
	UserFindByUserId(context.Context, *SpaceCondition) (*model.Space, error)
	Count(context.Context, *SpaceCondition) (int64, error)
	ListPage(context.Context, *SpaceCondition) ([]*model.Space, error)
	ListPageWithUser(context.Context, *SpaceCondition) ([]*v1.SpaceAndUserData, error)
	Delete(context.Context, int64) error
	FindUserSpaceExits(context.Context, int64, int32) (bool, error)
}

type SpaceUseCase struct {
	sRepo     SpaceRepo
	log       *log.Helper
	tx        Transaction
	snow      *SnowflakeUseCase
	spaceUser *SpaceUserUseCase
}

// NewSpaceUseCase .
func NewSpaceUseCase(space SpaceRepo, logger log.Logger, tx Transaction, snow *SnowflakeUseCase, spaceUser *SpaceUserUseCase) *SpaceUseCase {
	return &SpaceUseCase{
		log:       log.NewHelper(logger),
		sRepo:     space,
		tx:        tx,
		snow:      snow,
		spaceUser: spaceUser,
	}
}

var userLocks sync.Map // 并发安全的map

func getLock(userId int64) *sync.Mutex {
	lock, _ := userLocks.LoadOrStore(userId, &sync.Mutex{})
	return lock.(*sync.Mutex)
}
func releaseLock(userId int64, lock *sync.Mutex) {
	// 尝试加锁，如果成功，说明没有其他协程在使用
	if lock.TryLock() {
		userLocks.Delete(userId) // 从 sync.Map 移除
		lock.Unlock()            // 立即解锁（此时已无引用，Go GC 会回收）
	}
	// 如果不能加锁，说明有其他协程还在使用，暂时不删除
}

// FillSpaceLever 填充空间等级数据 直接修改外部对象
func (s *SpaceUseCase) FillSpaceLever(space *model.Space) error {
	switch space.SpaceLevel {
	case constant.SpaceCommon:
		*space = model.Space{
			SpaceLevel: constant.SpaceCommon,
			MaxSize:    constant.SpaceCommonMaxSize,
			MaxCount:   constant.SpaceCommonMaxCount,
		}
		return nil
	case constant.SpaceFlagship:
		*space = model.Space{
			SpaceLevel: constant.SpaceFlagship,
			MaxSize:    constant.SpaceFlagshipMaxSize,
			MaxCount:   constant.SpaceFlagshipMaxCount,
		}
		return nil
	case constant.SpaceProfessional:
		*space = model.Space{
			SpaceLevel: constant.SpaceProfessional,
			MaxSize:    constant.SpaceProfessionalMaxSize,
			MaxCount:   constant.SpaceProfessionalMaxCount,
		}
		return nil
	default: // 默认
		*space = model.Space{
			SpaceLevel: constant.SpaceCommon,
			MaxSize:    constant.SpaceCommonMaxSize,
			MaxCount:   constant.SpaceCommonMaxCount,
		}
		return nil
	}
}

func (s *SpaceUseCase) SpaceCreate(ctx context.Context, req *v1.SpaceCreateRequest) error {
	space := &model.Space{}
	space.SpaceLevel = int32(req.SpaceLevel)
	// 填充空间等级信息
	if err := s.FillSpaceLever(space); err != nil {
		return err
	}
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	// 普通用户只能创建一般级空间
	if req.GetSpaceLevel() != constant.SpaceCommon && claims.RoleKey == constant.RoleUser {
		return constant.ErrSpaceNoAuthCreate
	}
	now := time.Now()
	space.ID = s.snow.GenOnlyId()
	space.SpaceName = req.SpaceName
	space.UserID = claims.UserID
	space.CreatedAt = now
	space.UpdatedAt = now
	space.SpaceType = req.SpaceType
	// 添加用户级锁 防止用户创建多个空间
	lock := getLock(claims.UserID)
	lock.Lock()
	// 避免死锁与内存泄漏
	defer func() {
		lock.Unlock()
		releaseLock(claims.UserID, lock)
	}()
	return s.tx.Transaction(ctx, func(ctx context.Context) error {
		// 查询用户对应空间类型是否存在
		if exits, err := s.sRepo.FindUserSpaceExits(ctx, claims.UserID, space.SpaceType); err != nil || exits {
			if err != nil {
				return err
			}
			return constant.ErrSpaceHasExist
		}
		err := s.sRepo.Create(ctx, space)
		if err != nil {
			return err
		}
		if space.SpaceType == constant.SpaceTypeTeam {
			err = s.spaceUser.SpaceUserCreate(ctx, &model.SpaceUser{
				SpaceID:   space.ID,
				UserID:    claims.UserID,
				SpaceRole: constant.SpaceRoleAdmin,
			})
		}
		return err
	})
}

func (s *SpaceUseCase) SpaceUpdate(ctx context.Context, space *model.Space) error {
	spaceOld, err := s.sRepo.FindById(ctx, space.ID)
	if err != nil {
		return err
	}
	spaceOld.UpdatedAt = time.Now()
	spaceOld.SpaceName = space.SpaceName
	spaceOld.SpaceLevel = space.SpaceLevel
	spaceOld.MaxSize = space.MaxSize
	spaceOld.MaxCount = space.MaxCount
	return s.sRepo.UpdateById(ctx, spaceOld)
}

func (s *SpaceUseCase) SpaceUpdateFromPicture(ctx context.Context, space *model.Space) error {
	return s.sRepo.UpdateCapacity(ctx, space)
}

// SpaceListWithUser 管理员专用
func (s *SpaceUseCase) SpaceListWithUser(ctx context.Context, condition *SpaceCondition) ([]*v1.SpaceAndUserData, int64, error) {
	count, err := s.sRepo.Count(ctx, condition)
	if err != nil {
		return nil, 0, err
	}
	page, err := s.sRepo.ListPageWithUser(ctx, condition)
	if err != nil {
		return nil, 0, err
	}
	return page, count, nil
}

// SpaceDelete .
func (s *SpaceUseCase) SpaceDelete(ctx context.Context, id int64) error {
	return s.sRepo.Delete(ctx, id)
}

// UserFindById 用户查询自己空间
func (s *SpaceUseCase) UserFindById(ctx context.Context, id int64) (*model.Space, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, constant.ErrUserAccountHasException
	}
	return s.sRepo.UserFindById(ctx, &SpaceCondition{
		Id:     id,
		UserID: claims.UserID,
	})
}

// UserFindByUserId 根据用户id查询自己的空间
func (s *SpaceUseCase) UserFindByUserId(ctx context.Context, spaceType int32) (*model.Space, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, constant.ErrUserAccountHasException
	}
	return s.sRepo.UserFindByUserId(ctx, &SpaceCondition{
		UserID:    claims.UserID,
		SpaceType: spaceType,
	})
}

// SpaceEdit 用户编辑自己空间
func (s *SpaceUseCase) SpaceEdit(ctx context.Context, req *v1.SpaceEditRequest) error {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return constant.ErrUserAccountHasException
	}
	// 普通用户只能创建一般级空间
	if req.GetSpaceLevel() != constant.SpaceCommon && claims.RoleKey == constant.RoleUser {
		return constant.ErrUserAccountHasException
	}
	atoi, err := strconv.Atoi(req.Id)
	if err != nil {
		return constant.ErrParams
	}
	spaceOld, err := s.sRepo.UserFindById(ctx, &SpaceCondition{
		Id:     int64(atoi),
		UserID: claims.UserID,
	})
	spaceOld.SpaceName = req.SpaceName
	spaceOld.SpaceLevel = int32(req.SpaceLevel)
	if err := s.FillSpaceLever(spaceOld); err != nil {
		return err
	}
	return s.sRepo.UpdateById(ctx, spaceOld)
}

// SpaceFind 根据Id获取空间信息
func (s *SpaceUseCase) SpaceFind(ctx context.Context, id int64) (*model.Space, error) {
	return s.sRepo.FindById(ctx, id)
}

// SpaceUsage 获取空间资源情况
func (s *SpaceUseCase) SpaceUsage(ctx context.Context, id int64) (*model.Space, error) {
	return s.sRepo.FindById(ctx, id)

}

// SpaceAnalyzeRank 查询排名前10(默认)的空间信息
func (s *SpaceUseCase) SpaceAnalyzeRank(ctx context.Context, topN int32) ([]*model.Space, error) {
	return s.sRepo.FindRank(ctx, topN)
}

// CheckAuthSpace 校验空间访问权限
func (s *SpaceUseCase) CheckAuthSpace(ctx context.Context, spaceId int64, capacity bool) error {
	// 公共图库 一定合法
	if spaceId == 0 {
		return nil
	}
	space, err := s.SpaceFind(ctx, spaceId)
	if err != nil {
		return err
	}
	// 空间容量校验只在插入的时候校验
	if capacity {
		if err := s.CheckSpaceCapacity(ctx, space); err != nil {
			return err
		}
	}
	claim, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	// 不是管理员 还不是用户本人 并且空间为私有空间 无权限操作
	if claim.RoleKey != constant.RoleUser && claim.UserID != space.UserID && space.SpaceType == constant.SpaceTypePrivate {
		return constant.ErrSpaceNotAuth
	}
	return nil
}

// CheckAuthSpaceAnalyse 校验空间分析权限
func (s *SpaceUseCase) CheckAuthSpaceAnalyse(ctx context.Context, spaceId int64) error {
	// 获取当前用户身份信息
	claim, err := authz.FromContext(ctx)
	if err != nil {
		return err
	}
	// 公共空间或全部空间仅可管理员访问
	if spaceId == 0 && claim.RoleKey != constant.RoleUser {
		return nil
	}
	// 私有空间仅可本人或管理员访问
	space, err := s.SpaceFind(ctx, spaceId)
	if err != nil {
		return err
	}
	// 不是管理员 还不是用户本人 无权限操作
	if claim.RoleKey != constant.RoleUser && claim.UserID != space.UserID {
		return constant.ErrSpaceNotAuth
	}
	return nil
}

// CheckSpaceCapacity 校验空间 容量
func (s *SpaceUseCase) CheckSpaceCapacity(ctx context.Context, space *model.Space) error {
	// 空间容量校验
	if space.TotalSize > space.MaxSize {
		return constant.ErrSpaceCapacity
	}
	if space.TotalCount > space.MaxCount {
		return constant.ErrSpaceCount
	}
	return nil
}
