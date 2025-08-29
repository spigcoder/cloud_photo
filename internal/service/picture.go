package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	util "dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/bufbuild/protovalidate-go"
	"github.com/go-kratos/kratos/v2/log"
)

//对接http和服务端，

type PictureService struct {
	log *log.Helper
	v1.UnimplementedPictureServiceServer
	user    *biz.SysUserUseCase
	picture *biz.PictureUseCase
}

func NewPictureService(userCase *biz.SysUserUseCase, picture *biz.PictureUseCase, logger log.Logger) *PictureService {
	return &PictureService{
		log:     log.NewHelper(log.With(logger, "module", "service/picture")),
		picture: picture,
		user:    userCase,
	}
}

func (p *PictureService) PictureEdit(ctx context.Context, req *v1.PictureEditRequest) (*v1.PictureEditResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	err := p.picture.EditPicture(ctx, req)
	return &v1.PictureEditResponse{}, err
}

func (p *PictureService) PictureList(ctx context.Context, req *v1.PictureListRequest) (*v1.PictureListResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	spaceId, err := strconv.Atoi(req.SpaceId)
	if err != nil {
		return nil, constant.ErrParams
	}
	pictures, total, err := p.picture.ListPage(ctx, &biz.PictureListCondition{
		Pid:          req.Pid,
		Category:     req.Category,
		ReviewStatus: req.ReviewStatus,
		Tags:         req.Tags,
		PicSize:      req.PicSize,
		PicWidth:     req.PicWidth,
		PicHeight:    req.PicHeight,
		PicFormat:    req.PicFormat,
		PicScale:     req.PicScale,
		SearchText:   req.SearchText,
		SpaceId:      int64(spaceId),
		Page:         req.Page,
		Size:         req.Size,
		PicName:      req.PicName,
		Introduction: req.Introduction,
	})
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.PictureData, len(pictures))
	var tags []string
	for i, v := range pictures {
		tags = nil
		if v.Tags != "" {
			err := json.Unmarshal([]byte(v.Tags), &tags)
			if err != nil {
				return nil, constant.ErrParams
			}
		}
		replayData[i] = &v1.PictureData{
			Id:            strconv.FormatInt(v.ID, 10),
			Pid:           strconv.FormatInt(v.Pid, 10),
			Url:           v.URL,
			PicName:       v.PicName,
			PicSize:       v.PicSize,
			PicWidth:      int64(v.PicWidth),
			PicHeight:     int64(v.PicHeight),
			PicScale:      int64(v.PicScale),
			PicFormat:     v.PicFormat,
			Category:      v.Category,
			Introduction:  v.Introduction,
			Tags:          tags,
			CreatedAt:     util.NewTimestamp(v.CreatedAt),
			EditAt:        util.NewTimestamp(v.EditAt),
			UpdatedAt:     util.NewTimestamp(v.UpdatedAt),
			ReviewStatus:  v.ReviewStatus,
			ReviewerId:    strconv.FormatInt(v.ReviewerID, 10),
			ReviewAt:      util.NewTimestamp(v.ReviewAt),
			ReviewMessage: v.ReviewMessage,
			Webp:          v.Webp,
			ThumbnailUrl:  v.ThumbnailURL,
			SpaceId:       strconv.FormatInt(v.SpaceID, 10),
			Ave:           v.Ave,
		}
	}
	return &v1.PictureListResponse{
		Records: replayData,
		Total:   total,
	}, nil
}

func (p *PictureService) PictureSpaceListCache(ctx context.Context, req *v1.PictureListRequest) (*v1.PictureListUsingResponse, error) {
	return p.PictureListCache(ctx, req)
}

func (p *PictureService) PictureListCache(ctx context.Context, req *v1.PictureListRequest) (*v1.PictureListUsingResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	spaceId, err := strconv.Atoi(req.SpaceId)
	if err != nil {
		return nil, constant.ErrParams
	}

	start, _ := time.Parse(time.RFC3339, req.StartEditTime)
	end, _ := time.Parse(time.RFC3339, req.EndEditTime)
	pictures, total, err := p.picture.ListPageCache(ctx, &biz.PictureListCondition{
		Pid:           req.Pid,
		Category:      req.Category,
		ReviewStatus:  constant.Pass, //仅能查阅已审核图片
		Tags:          req.Tags,
		PicSize:       req.PicSize,
		PicWidth:      req.PicWidth,
		PicHeight:     req.PicHeight,
		PicFormat:     req.PicFormat,
		PicScale:      req.PicScale,
		SearchText:    req.SearchText,
		SpaceId:       int64(spaceId),
		StartEditTime: start,
		EndEditTime:   end,
		Page:          req.Page,
		Size:          req.Size,
		PicName:       req.PicName,
		Introduction:  req.Introduction,
		Ave:           req.Ave,
	})
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.PictureUsingList, len(pictures))
	var tags []string
	for i, v := range pictures {
		tags = nil
		if v.Tags != "" {
			err := json.Unmarshal([]byte(v.Tags), &tags)
			if err != nil {
				return nil, constant.ErrParams
			}
		}
		replayData[i] = &v1.PictureUsingList{
			Id:           strconv.FormatInt(v.ID, 10),
			Pid:          strconv.FormatInt(v.Pid, 10),
			Url:          v.URL,
			PicName:      v.PicName,
			Category:     v.Category,
			Tags:         tags,
			Webp:         v.Webp,
			SpaceId:      strconv.FormatInt(v.SpaceID, 10),
			ThumbnailUrl: v.ThumbnailURL,
		}
	}
	return &v1.PictureListUsingResponse{
		Records: replayData,
		Total:   total,
	}, nil
}

// PictureListUsing 分页查询图片用户使用
func (p *PictureService) PictureListUsing(ctx context.Context, req *v1.PictureListRequest) (*v1.PictureListUsingResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	spaceId, err := strconv.Atoi(req.SpaceId)
	if err != nil {
		return nil, constant.ErrParams
	}
	start, _ := time.Parse(time.RFC3339, req.StartEditTime)
	end, _ := time.Parse(time.RFC3339, req.EndEditTime)
	pictures, total, err := p.picture.ListPage(ctx, &biz.PictureListCondition{
		Pid:           req.Pid,
		Category:      req.Category,
		ReviewStatus:  constant.Pass, //仅能查阅已审核图片
		Tags:          req.Tags,
		PicSize:       req.PicSize,
		PicWidth:      req.PicWidth,
		PicHeight:     req.PicHeight,
		PicFormat:     req.PicFormat,
		PicScale:      req.PicScale,
		SearchText:    req.SearchText,
		SpaceId:       int64(spaceId),
		Page:          req.Page,
		Size:          req.Size,
		PicName:       req.PicName,
		Introduction:  req.Introduction,
		StartEditTime: start,
		EndEditTime:   end,
		Ave:           req.Ave,
	})
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.PictureUsingList, len(pictures))
	var tags []string
	for i, v := range pictures {
		tags = nil
		if v.Tags != "" {
			err := json.Unmarshal([]byte(v.Tags), &tags)
			if err != nil {
				return nil, constant.ErrParams
			}
		}
		replayData[i] = &v1.PictureUsingList{
			Id:           strconv.FormatInt(v.ID, 10),
			Pid:          strconv.FormatInt(v.Pid, 10),
			Url:          v.URL,
			PicName:      v.PicName,
			Category:     v.Category,
			Tags:         tags,
			Webp:         v.Webp,
			SpaceId:      strconv.FormatInt(v.SpaceID, 10),
			ThumbnailUrl: v.ThumbnailURL,
		}
	}
	return &v1.PictureListUsingResponse{
		Records: replayData,
		Total:   total,
	}, nil
}

func (p *PictureService) PictureUpdate(ctx context.Context, req *v1.PictureUpdateRequest) (*v1.PictureUpdateResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	err := p.picture.UpdatePicture(ctx, req)
	return &v1.PictureUpdateResponse{}, err
}

func (p *PictureService) PictureDelete(ctx context.Context, req *v1.PictureDeleteRequest) (*v1.PictureDeleteResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	atoi, err := strconv.Atoi(req.Pid)
	if err != nil {
		return nil, constant.ErrUserNotFound
	}
	err = p.picture.DeletePicture(ctx, int64(atoi))
	return &v1.PictureDeleteResponse{}, err
}
func (p *PictureService) PictureTagCategory(ctx context.Context, req *v1.PictureTagCategoryRequest) (*v1.PictureTagCategoryResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	return &v1.PictureTagCategoryResponse{
		Tags:     []string{"热门", "搞笑", "生活", "高清", "校园"},
		Category: []string{"模板", "素材", "海报", "表情包"},
	}, nil
}
func (p *PictureService) PictureFindById(ctx context.Context, req *v1.PictureFindByIdRequest) (*v1.PictureFindByIdResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.SpaceId)
	data, err := p.picture.FindByIdPicture(ctx, &biz.PictureListCondition{
		Pid:     req.Pid,
		SpaceId: int64(atoi),
	})
	if err != nil {
		p.log.Warn(err)
		return nil, err
	}
	var tags []string
	if data.Tags != "" {
		err = json.Unmarshal([]byte(data.Tags), &tags)
		if err != nil {
			return nil, constant.ErrParams
		}
	}
	return &v1.PictureFindByIdResponse{
		Data: &v1.PictureData{
			Id:           strconv.FormatInt(data.ID, 10),
			Pid:          strconv.FormatInt(data.Pid, 10),
			Url:          data.URL,
			Webp:         data.Webp,
			ThumbnailUrl: data.ThumbnailURL,
			PicName:      data.PicName,
			PicSize:      data.PicSize,
			PicWidth:     int64(data.PicWidth),
			PicHeight:    int64(data.PicHeight),
			PicScale:     int64(data.PicScale),
			PicFormat:    data.PicFormat,
			Category:     data.Category,
			Introduction: data.Introduction,
			Tags:         tags,
			CreatedAt:    util.NewTimestamp(data.CreatedAt),
			EditAt:       util.NewTimestamp(data.EditAt),
			UpdatedAt:    util.NewTimestamp(data.UpdatedAt),
			SpaceId:      strconv.FormatInt(data.SpaceID, 10),
			Ave:          data.Ave,
		},
	}, nil
}
func (p *PictureService) PictureAndUserFindById(ctx context.Context, req *v1.PictureAndUserFindByIdRequest) (*v1.PictureAndUserFindByIdResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	data, err := p.picture.FindByIdPicture(ctx, &biz.PictureListCondition{
		Pid: req.Pid,
	})
	if err != nil {
		p.log.Warn(err)
		return nil, err
	}
	user, err := p.user.FindSysUserById(ctx, data.UserID)
	if err != nil {
		p.log.Warn(err)
		return nil, err
	}
	var tags []string
	if data.Tags != "" {
		err = json.Unmarshal([]byte(data.Tags), &tags)
		if err != nil {
			return nil, constant.ErrParams
		}
	}
	return &v1.PictureAndUserFindByIdResponse{
		Pid:          strconv.FormatInt(data.Pid, 10),
		Url:          data.URL,
		Webp:         data.Webp,
		ThumbnailUrl: data.ThumbnailURL,
		PicName:      data.PicName,
		PicSize:      data.PicSize,
		PicWidth:     int64(data.PicWidth),
		PicHeight:    int64(data.PicHeight),
		PicScale:     float32(data.PicScale),
		PicFormat:    data.PicFormat,
		Category:     data.Category,
		Tags:         tags,
		CreatedAt:    data.CreatedAt.Format(time.DateTime),
		SpaceId:      strconv.FormatInt(data.SpaceID, 10),
		User: &v1.UserData{
			Uid:      strconv.FormatInt(user.UID, 10),
			Username: user.Username,
			Nickname: user.NickName,
			Avatar:   user.Avatar,
			RoleId:   int32(user.RoleID),
			Status:   user.Status,
		},
	}, nil
}

func (p *PictureService) PictureReview(ctx context.Context, req *v1.PictureReviewRequest) (*v1.PictureReviewResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	atoi, err := strconv.Atoi(req.Pid)
	if err != nil {
		return nil, constant.ErrNotFound
	}
	picture := &model.Picture{
		Pid:           int64(atoi),
		ReviewStatus:  req.ReviewStatus,
		ReviewMessage: req.ReviewMessage,
	}
	err = p.picture.ReviewPicture(ctx, picture)
	if err != nil {
		return nil, err
	}
	return &v1.PictureReviewResponse{}, nil
}
func (p *PictureService) PictureUploadByBatch(ctx context.Context, req *v1.PictureUploadByBatchRequest) (*v1.PictureUploadByBatchResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	count, err := p.picture.BatchPicture(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.PictureUploadByBatchResponse{
		Count: count,
	}, nil
}

func (p *PictureService) PictureSearchBySearch(ctx context.Context, req *v1.PictureSearchBySearchRequest) (*v1.PictureSearchBySearchResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	pictures, err := p.picture.PictureSearchByPicture(ctx, req.Url)
	if err != nil {
		return nil, err
	}
	var result []*v1.PictureSearchBySearch
	for _, v := range pictures {
		result = append(result, &v1.PictureSearchBySearch{
			ThumbUrl: v.ThumbUrl,
			FormUrl:  v.FormUrl,
		})
	}
	return &v1.PictureSearchBySearchResponse{Records: result}, nil
}
func (p *PictureService) PictureSearchByColor(ctx context.Context, req *v1.PictureSearchByColorRequest) (*v1.PictureSearchByColorResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	spaceId, err := strconv.Atoi(req.SpaceId)
	if err != nil {
		return nil, constant.ErrParams
	}
	pictures, total, err := p.picture.ListPageByColor(ctx, &biz.PictureListCondition{
		SpaceId: int64(spaceId),
		Ave:     req.Color,
	})
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.PictureUsingList, len(pictures))
	var tags []string
	for i, v := range pictures {
		tags = nil
		if v.Tags != "" {
			err := json.Unmarshal([]byte(v.Tags), &tags)
			if err != nil {
				return nil, constant.ErrParams
			}
		}
		replayData[i] = &v1.PictureUsingList{
			Id:           strconv.FormatInt(v.ID, 10),
			Pid:          strconv.FormatInt(v.Pid, 10),
			Url:          v.URL,
			PicName:      v.PicName,
			Category:     v.Category,
			Tags:         tags,
			Webp:         v.Webp,
			SpaceId:      strconv.FormatInt(v.SpaceID, 10),
			ThumbnailUrl: v.ThumbnailURL,
		}
	}
	return &v1.PictureSearchByColorResponse{
		Records: replayData,
		Total:   total,
	}, nil
}

func (p *PictureService) PictureListEdit(ctx context.Context, req *v1.PictureListEditRequest) (*v1.PictureListEditResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	spaceId, _ := strconv.Atoi(req.SpaceId)
	var ids []int64
	for _, v := range req.Pid {
		atoi, _ := strconv.Atoi(v)
		ids = append(ids, int64(atoi))
	}
	err := p.picture.ListEdit(ctx, ids, &biz.PictureListCondition{
		Category: req.Category,
		Tags:     req.Tags,
		SpaceId:  int64(spaceId),
		PicName:  req.PicName,
	})
	return &v1.PictureListEditResponse{}, err
}

func (p *PictureService) PictureCreateOutPaintingTask(ctx context.Context, req *v1.PictureCreateOutPaintingTaskRequest) (*v1.PictureCreateOutPaintingTaskResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	task, err := p.picture.CreateOutPaintingTask(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.PictureCreateOutPaintingTaskResponse{
		TaskId: task,
	}, nil
}

func (p *PictureService) PictureGetOutPaintingTask(ctx context.Context, req *v1.PictureGetOutPaintingTaskRequest) (*v1.PictureGetOutPaintingTaskResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, util.ErrorValidateConvertKratos(err)
	}
	success, task, err := p.picture.GetPaintingTask(ctx, req.TaskId)
	if err != nil {
		return &v1.PictureGetOutPaintingTaskResponse{
			ImageUrl:   task,
			IsSuccess:  success,
			ErrMessage: fmt.Sprintf("%s", err.Error()),
		}, nil
	}
	return &v1.PictureGetOutPaintingTaskResponse{
		ImageUrl:   task,
		IsSuccess:  success,
		ErrMessage: "",
	}, nil
}
