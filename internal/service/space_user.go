package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg"
	"strconv"

	"github.com/bufbuild/protovalidate-go"

	"github.com/go-kratos/kratos/v2/log"
)

type SpaceUserService struct {
	v1.UnimplementedSpaceUserServiceServer
	log       *log.Helper
	spaceUser *biz.SpaceUserUseCase
}

func NewSpaceUserService(spaceUser *biz.SpaceUserUseCase, logger log.Logger) *SpaceUserService {
	return &SpaceUserService{
		spaceUser: spaceUser,
		log:       log.NewHelper(log.With(logger, "module", "service/roles")),
	}
}

func (s *SpaceUserService) SpaceUserCreate(ctx context.Context, req *v1.SpaceUserCreateRequest) (*v1.SpaceUserCreateResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	spaceId, _ := strconv.Atoi(req.SpaceId)
	userId, _ := strconv.Atoi(req.UserId)
	err := s.spaceUser.SpaceUserCreate(ctx, &model.SpaceUser{
		SpaceID:   int64(spaceId),
		UserID:    int64(userId),
		SpaceRole: req.SpaceRole,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUserCreateResponse{}, nil
}
func (s *SpaceUserService) SpaceUserEdit(ctx context.Context, req *v1.SpaceUserEditRequest) (*v1.SpaceUserEditResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	spaceId, _ := strconv.Atoi(req.SpaceId)
	userId, _ := strconv.Atoi(req.UserId)
	err := s.spaceUser.SpaceUserEdit(ctx, &model.SpaceUser{
		SpaceID:   int64(spaceId),
		SpaceRole: req.SpaceRole,
		UserID:    int64(userId),
	})
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUserEditResponse{}, nil
}
func (s *SpaceUserService) SpaceUserQuery(ctx context.Context, req *v1.SpaceUserQueryRequest) (*v1.SpaceUserQueryResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	spaceId, _ := strconv.Atoi(req.SpaceId)
	userId, _ := strconv.Atoi(req.UserId)
	id, _ := strconv.Atoi(req.Id)
	spaceUser, err := s.spaceUser.SpaceUserQuery(ctx, &biz.SpaceUserCondition{
		SpaceId:   int64(spaceId),
		SpaceRole: req.SpaceRole,
		UserId:    int64(userId),
		Id:        int64(id),
	})
	if err != nil {
		return nil, err
	}
	record := make([]*v1.SpaceUserAndSysUser, len(spaceUser))
	for i, v := range spaceUser {
		record[i] = &v1.SpaceUserAndSysUser{
			SpaceUser: &v1.SpaceUserData{
				Id:        strconv.FormatInt(v.Id, 10),
				SpaceId:   strconv.FormatInt(v.SpaceId, 10),
				SpaceRole: v.SpaceRole,
				UserId:    strconv.FormatInt(v.UserId, 10),
				CreatedAt: v.CreatedAt,
				EditAt:    v.EditAt,
			},
			SysUser: &v1.UserData{
				Uid:      strconv.FormatInt(v.Uid, 10),
				Username: v.Username,
				Avatar:   v.Avatar,
			},
		}
	}
	return &v1.SpaceUserQueryResponse{
		Record: record,
	}, nil
}

func (s *SpaceUserService) SpaceUserDelete(ctx context.Context, req *v1.SpaceUserDeleteRequest) (*v1.SpaceUserDeleteResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	id, _ := strconv.Atoi(req.Id)
	if err := s.spaceUser.SpaceUserDelete(ctx, int64(id)); err != nil {
		return nil, err
	}
	return &v1.SpaceUserDeleteResponse{}, nil
}

func (s *SpaceUserService) SpaceUserRole(ctx context.Context, req *v1.SpaceUserRoleRequest) (*v1.SpaceUserRoleResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	spaceId, _ := strconv.Atoi(req.SpaceId)
	role, err := s.spaceUser.SpaceUserGetRole(ctx, int64(spaceId))
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUserRoleResponse{
		Role: role,
	}, nil
}
func (s *SpaceUserService) SpaceUserList(ctx context.Context, req *v1.SpaceUserListRequest) (*v1.SpaceUserListResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	list, err := s.spaceUser.SpaceUserListMy(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUserListResponse{
		SpaceUser: list,
	}, nil
}
func (s *SpaceUserService) SpaceUserDeleteUser(ctx context.Context, req *v1.SpaceUserDeleteUserRequest) (*v1.SpaceUserDeleteUserResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	userId, _ := strconv.Atoi(req.UserId)
	spaceId, _ := strconv.Atoi(req.SpaceId)
	err := s.spaceUser.SpaceUserDeleteUser(ctx, &model.SpaceUser{
		UserID:  int64(userId),
		SpaceID: int64(spaceId),
	})
	if err != nil {
		return nil, err
	}
	return &v1.SpaceUserDeleteUserResponse{}, nil
}
