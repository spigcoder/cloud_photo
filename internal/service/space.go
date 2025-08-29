package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/bufbuild/protovalidate-go"

	"github.com/go-kratos/kratos/v2/log"
)

type SpaceService struct {
	v1.UnimplementedSpaceServiceServer
	log   *log.Helper
	space *biz.SpaceUseCase
}

func NewSpaceService(space *biz.SpaceUseCase, logger log.Logger) *SpaceService {
	return &SpaceService{
		space: space,
		log:   log.NewHelper(log.With(logger, "module", "service/space")),
	}
}

func (s *SpaceService) SpaceCreate(ctx context.Context, req *v1.SpaceCreateRequest) (*v1.SpaceCreateResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	if err := s.space.SpaceCreate(ctx, req); err != nil {
		return nil, err
	}
	return &v1.SpaceCreateResponse{}, nil
}

func (s *SpaceService) SpaceUpdate(ctx context.Context, req *v1.SpaceUpdateRequest) (*v1.SpaceUpdateResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, constant.ErrParams
	}
	err = s.space.SpaceUpdate(ctx, &model.Space{
		ID:         int64(atoi),
		SpaceName:  req.SpaceName,
		SpaceLevel: int32(req.SpaceLevel),
		MaxSize:    req.MaxSize,
		MaxCount:   req.MaxCount,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUpdateResponse{}, nil
}

func (s *SpaceService) SpaceListWithUser(ctx context.Context, req *v1.SpaceListWithUserRequest) (*v1.SpaceListWithUserResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Id)
	uid, _ := strconv.Atoi(req.UserId)
	spaceWithUser, count, err := s.space.SpaceListWithUser(ctx, &biz.SpaceCondition{
		Id:         int64(atoi),
		SpaceName:  req.SpaceName,
		SpaceLevel: int32(req.SpaceLevel),
		UserID:     int64(uid),
		Page:       req.Page,
		Size:       req.Size,
	})
	if err != nil {
		return nil, err
	}
	spaces := make([]*v1.SpaceAndUserResponse, len(spaceWithUser))
	for i, space := range spaceWithUser {
		spaces[i] = &v1.SpaceAndUserResponse{
			Id:         space.Id,
			SpaceName:  space.SpaceName,
			SpaceLevel: space.SpaceLevel,
			MaxSize:    space.MaxSize,
			MaxCount:   space.MaxCount,
			TotalSize:  space.TotalSize,
			TotalCount: space.TotalCount,
			CreatedAt:  space.CreatedAt,
			UpdatedAt:  space.UpdatedAt,
			UserId:     space.UserId,
			EditAt:     space.EditAt,
			SpaceType:  space.SpaceType,
			User: &v1.UserData{
				Uid:      space.Uid,
				Username: space.Username,
				Nickname: space.Nickname,
				Avatar:   space.Avatar,
				Status:   space.Status,
			},
		}
	}
	return &v1.SpaceListWithUserResponse{
		Records: spaces,
		Total:   int32(count),
	}, nil
}

func (s *SpaceService) SpaceDelete(ctx context.Context, req *v1.SpaceDeleteRequest) (*v1.SpaceDeleteResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, constant.ErrParams
	}
	err = s.space.SpaceDelete(ctx, int64(atoi))
	if err != nil {
		return nil, err
	}
	return &v1.SpaceDeleteResponse{}, nil
}

// 根据空间id进行查询
func (s *SpaceService) SpaceUserFindById(ctx context.Context, req *v1.SpaceUserFindByIdRequest) (*v1.SpaceUserFindByIdResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, constant.ErrParams
	}
	space, err := s.space.UserFindById(ctx, int64(atoi))
	if err != nil {
		return nil, constant.ErrSpaceNotExist
	}
	return &v1.SpaceUserFindByIdResponse{
		Data: &v1.SpaceData{
			Id:         strconv.FormatInt(space.ID, 10),
			SpaceName:  space.SpaceName,
			SpaceLevel: int64(space.SpaceLevel),
			MaxSize:    space.MaxSize,
			MaxCount:   space.MaxCount,
			TotalSize:  space.TotalSize,
			TotalCount: space.TotalCount,
			CreatedAt:  space.CreatedAt.Format(time.DateTime),
			UpdatedAt:  space.UpdatedAt.Format(time.DateTime),
			UserId:     strconv.FormatInt(space.UserID, 10),
			EditAt:     space.EditAt.Format(time.DateTime),
			SpaceType:  space.SpaceType,
		},
	}, nil
}

// 根据用户ID进行查询
func (s *SpaceService) SpaceUserFindByUserId(ctx context.Context, req *v1.SpaceUserFindByUserIdRequest) (*v1.SpaceUserFindByUserIdResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	space, err := s.space.UserFindByUserId(ctx, req.SpaceType)
	if err != nil {
		// 找不到数据 返回空值
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &v1.SpaceUserFindByUserIdResponse{
				Data: &v1.SpaceData{
					Id: "",
				},
			}, nil
		}
		return nil, constant.ErrSpaceNotExist
	}
	return &v1.SpaceUserFindByUserIdResponse{
		Data: &v1.SpaceData{
			Id:         strconv.FormatInt(space.ID, 10),
			SpaceName:  space.SpaceName,
			SpaceLevel: int64(space.SpaceLevel),
			MaxSize:    space.MaxSize,
			MaxCount:   space.MaxCount,
			TotalSize:  space.TotalSize,
			TotalCount: space.TotalCount,
			CreatedAt:  space.CreatedAt.Format(time.DateTime),
			UpdatedAt:  space.UpdatedAt.Format(time.DateTime),
			UserId:     strconv.FormatInt(space.UserID, 10),
			EditAt:     space.EditAt.Format(time.DateTime),
		},
	}, nil
}

func (s *SpaceService) SpaceEdit(ctx context.Context, req *v1.SpaceEditRequest) (*v1.SpaceEditResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	err := s.space.SpaceEdit(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.SpaceEditResponse{}, nil
}

func (s *SpaceService) SpaceLeverList(ctx context.Context, req *v1.SpaceLeverListRequest) (*v1.SpaceLeverListResponse, error) {
	return &v1.SpaceLeverListResponse{
		Records: []*v1.SpaceLeverData{
			{
				Value:    constant.SpaceCommon,
				Text:     constant.SpaceCommonName,
				MaxSize:  constant.SpaceCommonMaxSize,
				MaxCount: constant.SpaceCommonMaxCount,
			},
			{
				Value:    constant.SpaceProfessional,
				Text:     constant.SpaceProfessionalName,
				MaxSize:  constant.SpaceProfessionalMaxSize,
				MaxCount: constant.SpaceProfessionalMaxCount,
			},
			{
				Value:    constant.SpaceFlagship,
				Text:     constant.SpaceFlagshipName,
				MaxSize:  constant.SpaceFlagshipMaxSize,
				MaxCount: constant.SpaceFlagshipMaxCount,
			},
		},
	}, nil
}
