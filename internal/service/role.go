package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	util "dream_cloud_chart/pkg"
	"strconv"

	"github.com/bufbuild/protovalidate-go"

	"github.com/go-kratos/kratos/v2/log"
)

type RolesService struct {
	v1.UnimplementedRolesServiceServer
	rc     *biz.SysRoleUseCase
	casbin *biz.CasbinRuleUseCase
	log    *log.Helper
}

func NewRolesService(rc *biz.SysRoleUseCase, logger log.Logger, casbin *biz.CasbinRuleUseCase) *RolesService {
	return &RolesService{
		rc:     rc,
		casbin: casbin,
		log:    log.NewHelper(log.With(logger, "module", "service/roles")),
	}
}

func (r *RolesService) CreateRoles(ctx context.Context, req *v1.CreateRolesRequest) (*v1.CreateRolesResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	rid, _ := strconv.Atoi(req.Rid)
	parentId, _ := strconv.Atoi(req.ParentId)
	_, err := r.rc.CreateRole(ctx, &model.SysRole{
		RoleName: req.RoleName,
		Status:   req.Status,
		RoleKey:  req.RoleKey,
		Remark:   req.Remark,
		ParentID: int64(parentId),
		Rid:      int64(rid),
	}, req.ApiIds)
	return &v1.CreateRolesResponse{}, err
}

func (r *RolesService) UpdateRoles(ctx context.Context, req *v1.UpdateRolesRequest) (*v1.UpdateRolesResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Rid)
	parentId, _ := strconv.Atoi(req.ParentId)
	_, err := r.rc.UpdateRole(ctx, &model.SysRole{
		Rid:      int64(atoi),
		RoleName: req.RoleName,
		Status:   req.Status,
		RoleKey:  req.RoleKey,
		Remark:   req.Remark,
		ParentID: int64(parentId),
	})
	return &v1.UpdateRolesResponse{}, err
}
func (r *RolesService) ListRoles(ctx context.Context, req *v1.ListRolesRequest) (*v1.ListRolesResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}

	roleList, total, err := r.rc.ListPage(ctx, req.RoleName, req.RoleKey, req.Status, req.Page, req.Size)
	if err != nil {
		return nil, err
	}
	data := make([]*v1.RoleData, len(roleList))
	for i, d := range roleList {
		data[i] = &v1.RoleData{
			Rid:      strconv.FormatInt(d.Rid, 10),
			RoleName: d.RoleName,
			Status:   d.Status,
			RoleKey:  d.RoleKey,
			CreateBy: d.CreateBy,
			UpdateBy: d.UpdateBy,
			Remark:   d.Remark,
			CreateAt: util.NewTimestamp(d.CreatedAt),
			UpdateAt: util.NewTimestamp(d.UpdatedAt),
			ParentId: strconv.FormatInt(d.ParentID, 10),
		}

	}
	return &v1.ListRolesResponse{
		Total: total,
		Roles: data,
	}, nil
}
func (r *RolesService) ChangeRoleStatus(ctx context.Context, req *v1.ChangeRoleStatusRequest) (*v1.ChangeRoleStatusResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}

	atoi, _ := strconv.Atoi(req.Rid)
	err := r.rc.ChangeRoleStatus(ctx, int64(atoi), req.Status)
	return &v1.ChangeRoleStatusResponse{}, err
}
func (r *RolesService) DeleteRoles(ctx context.Context, req *v1.DeleteRolesRequest) (*v1.DeleteRolesResponse, error) {
	// req.id 可以是多个，用逗号分隔
	ids := util.Split2Int64Slice(req.Id)
	err := r.rc.DeleteRole(ctx, ids)
	return &v1.DeleteRolesResponse{}, err
}
func (r *RolesService) GetRoles(ctx context.Context, req *v1.GetRolesRequest) (*v1.GetRolesResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}

	role, err := r.rc.GetRole(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetRolesResponse{
		Role: &v1.RoleData{
			Rid:      strconv.FormatInt(role.Rid, 10),
			RoleName: role.RoleName,
			Status:   role.Status,
			RoleKey:  role.RoleKey,
			CreateBy: role.CreateBy,
			UpdateBy: role.UpdateBy,
			Remark:   role.Remark,
			CreateAt: util.NewTimestamp(role.CreatedAt),
			UpdateAt: util.NewTimestamp(role.UpdatedAt),
			ParentId: strconv.FormatInt(role.ParentID, 10),
		},
	}, nil
}
func (r *RolesService) RolesTest(ctx context.Context, req *v1.RolesTestRequest) (*v1.RolesTestResponse, error) {
	err := r.rc.Test(ctx)
	if err != nil {
		return &v1.RolesTestResponse{}, err
	}
	return &v1.RolesTestResponse{}, nil
}

func (r *RolesService) GetRoleApis(ctx context.Context, req *v1.GetRoleApisRequest) (*v1.GetRoleApisResponse, error) {
	casbins, err := r.rc.GetRoleApis(ctx, req.RoleKey)
	if err != nil {
		return nil, err
	}
	apis := make([]*v1.CasbinData, len(casbins))
	for _, casbin := range casbins {
		apis = append(apis, &v1.CasbinData{
			Id:    strconv.FormatInt(casbin.ID, 10),
			Ptype: casbin.Ptype,
			V0:    casbin.V0,
			V1:    casbin.V1,
			V2:    casbin.V2,
		})
	}
	return &v1.GetRoleApisResponse{
		Records: apis,
	}, nil
}
func (r *RolesService) RoleApisDelete(ctx context.Context, req *v1.RoleApisDeleteRequest) (*v1.RoleApisDeleteResponse, error) {
	err := r.rc.RoleApisDelete(ctx, biz.SaveCondition{
		RoleKey: req.RoleKey,
		Ids:     req.Ids,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RoleApisDeleteResponse{}, nil
}
func (r *RolesService) RoleApisSave(ctx context.Context, req *v1.RoleApisSaveRequest) (*v1.RoleApisSaveResponse, error) {
	err := r.rc.RoleApisSave(ctx, biz.SaveCondition{
		RoleKey: req.RoleKey,
		Ids:     req.Ids,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RoleApisSaveResponse{}, nil
}
