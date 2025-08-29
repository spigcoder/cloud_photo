package biz

import (
	"context"
	"dream_cloud_chart/internal/pkg/common"
	"dream_cloud_chart/pkg/common/constant"
	"mime/multipart"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
)

// 这个模块就是使用用来封装对于cos的各种操作。
type PictureInfo struct {
	Url          string
	PicName      string
	PicFormat    string
	Webp         string
	ThumbnailUrl string
	Ave          string // 颜色平均分布
	PicSize      int64
	PicWidth     int64
	PicHeight    int64
	SpaceId      int64
	PicScale     float32
}

type PictureUploadCondition struct {
	SpaceId int64
}

// 真正操作Oss的地方
type OssRepo interface {
	// UploadFile 上传文件
	UploadFile(ctx context.Context, condition *PictureUploadCondition, file *multipart.FileHeader) (string, error)
	// UploadFileBytes 字节流上传文件
	UploadFileBytes(ctx context.Context, condition *PictureUploadCondition, fileBytes []byte) (*PictureInfo, error)
	// DownLoadFile 指定获取具体路径文件
	DownLoadFile(ctx context.Context, key string) ([]byte, error)

	UploadPictureAndParse(ctx context.Context, condition *PictureUploadCondition, file *multipart.FileHeader) (*PictureInfo, error)
	UploadPictureByUrl(ctx context.Context, condition *PictureUploadCondition, fileUrl string) (*PictureInfo, error)
	DeleteFile(ctx context.Context, key string) error
}

type OssUseCase struct {
	oss   OssRepo
	log   *log.Helper
	space *SpaceUseCase
}

func NewOssUseCase(oss OssRepo, logger log.Logger, space *SpaceUseCase) *OssUseCase {
	return &OssUseCase{
		oss:   oss,
		log:   log.NewHelper(logger),
		space: space,
	}
}

func (o *OssUseCase) UploadFile(ctx context.Context) (string, error) {
	file, header, err := common.FormFile(ctx)
	if err != nil {
		return "", err
	}
	spaceId, err := common.FormSpaceID(ctx)
	if err != nil {
		return "", err
	}
	atoi, err := strconv.Atoi(spaceId)
	if err != nil {
		return "", err
	}
	defer func(file multipart.File) {
		err := file.Close()
		if err != nil {
			o.log.Error("close file err", "err", err)
		}
	}(file)
	return o.oss.UploadFile(ctx, &PictureUploadCondition{
		SpaceId: int64(atoi),
	}, header)
}
func (o *OssUseCase) UploadFileBytes(ctx context.Context, fileBytes []byte) (*PictureInfo, error) {
	// 获取空间id
	spaceId, err := common.FormSpaceID(ctx)
	if err != nil {
		return nil, err
	}
	atoi, err := strconv.Atoi(spaceId)
	if err != nil {
		return nil, err
	}
	// 校验空间是否合法
	if err := o.space.CheckAuthSpace(ctx, int64(atoi), true); err != nil {
		return nil, err
	}
	return o.oss.UploadFileBytes(ctx, &PictureUploadCondition{SpaceId: int64(atoi)}, fileBytes)
}

func (o *OssUseCase) DownLoadFile(ctx context.Context, key string) ([]byte, error) {
	return o.oss.DownLoadFile(ctx, key)
}

// UploadPictureAndParse 文件上传并解析
func (o *OssUseCase) UploadPictureAndParse(ctx context.Context) (*PictureInfo, error) {
	// 获取登录用户id
	uid, err := common.GetLoginUid(ctx)
	if err != nil || uid == "" {
		return nil, constant.ErrUserNotLogin
	}
	// 获取文件
	file, handler, err := common.FormFile(ctx)
	if err != nil {
		return nil, err
	}
	// 释放资源
	defer func(file multipart.File) {
		err := file.Close()
		if err != nil {
			o.log.Error("close file err", "err", err)
		}
	}(file)
	// 获取空间
	spaceId, err := common.FormSpaceID(ctx)
	if err != nil {
		return nil, err
	}
	atoi, err := strconv.Atoi(spaceId)
	if err != nil {
		return nil, err
	}
	//校验空间权限
	if err := o.space.CheckAuthSpace(ctx, int64(atoi), true); err != nil {
		return nil, err
	}
	// 上传图片
	picInfo, err := o.oss.UploadPictureAndParse(ctx, &PictureUploadCondition{SpaceId: int64(atoi)}, handler)
	if err != nil {
		return nil, err
	}
	return &PictureInfo{
		Url:          picInfo.Url,
		PicName:      picInfo.PicName,
		PicSize:      picInfo.PicSize,
		PicWidth:     picInfo.PicWidth,
		PicHeight:    picInfo.PicHeight,
		PicScale:     picInfo.PicScale,
		PicFormat:    picInfo.PicFormat,
		Webp:         picInfo.Webp,
		ThumbnailUrl: picInfo.ThumbnailUrl,
		SpaceId:      int64(atoi),
		Ave:          picInfo.Ave,
	}, nil
}

// UploadPictureAndParseByUrl 根据路径上传文件并解析
func (o *OssUseCase) UploadPictureAndParseByUrl(ctx context.Context, picture *PictureInfo) (*PictureInfo, error) {
	uid, err := common.GetLoginUid(ctx)
	if err != nil {
		return nil, err
	}
	if uid == "" {
		return nil, constant.ErrUserNotLogin
	}
	// 空间合法性校验
	if err := o.space.CheckAuthSpace(ctx, picture.SpaceId, true); err != nil {
		return nil, err
	}
	byUrl, err := o.oss.UploadPictureByUrl(ctx, &PictureUploadCondition{SpaceId: picture.SpaceId}, picture.Url)
	if err != nil {
		return nil, err
	}
	return &PictureInfo{
		Url:          byUrl.Url,
		PicName:      byUrl.PicName,
		PicSize:      byUrl.PicSize,
		PicWidth:     byUrl.PicWidth,
		PicHeight:    byUrl.PicHeight,
		PicScale:     byUrl.PicScale,
		PicFormat:    byUrl.PicFormat,
		Webp:         byUrl.Webp,
		ThumbnailUrl: byUrl.ThumbnailUrl,
		SpaceId:      picture.SpaceId,
		Ave:          byUrl.Ave,
	}, nil
}

func (o *OssUseCase) DeleteFile(ctx context.Context, key string) error {
	return o.oss.DeleteFile(ctx, key)
}
