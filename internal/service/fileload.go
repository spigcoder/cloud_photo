package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/common"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
)

type FileUploadService struct {
	//用于封装对于oss的各种操作
	oss     *biz.OssUseCase
	picture *biz.PictureUseCase
	log     *log.Helper
	v1.UnimplementedFileLoadServiceServer
}

func NewFileUploadService(oss *biz.OssUseCase, picture *biz.PictureUseCase, logger log.Logger) *FileUploadService {
	return &FileUploadService{
		oss:     oss,
		picture: picture,
		log:     log.NewHelper(log.With(logger, "module", "service/fileload")),
	}
}

func (f *FileUploadService) FileLoad(ctx context.Context, req *v1.FileLoadRequest) (*v1.FileLoadResponse, error) {
	file, err := f.oss.UploadFile(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.FileLoadResponse{
		Url: file,
	}, nil
}

func (f *FileUploadService) DownLoad(ctx context.Context, req *v1.DownLoadRequest) (*v1.DownLoadResponse, error) {
	// key = 桶名/文件名.文件后缀
	bytes, err := f.oss.DownLoadFile(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	return &v1.DownLoadResponse{
		Bytes: bytes,
	}, nil
}

// FileLoadPictureAndParse 上传并解析图片
func (f *FileUploadService) FileLoadPictureAndParse(ctx context.Context, req *v1.FileLoadPictureAndParseRequest) (*v1.FileLoadPictureAndParseResponse, error) {
	file, err := f.oss.UploadPictureAndParse(ctx) // 上传并获取解析的图片信息
	if err != nil {
		return nil, err
	}
	pid, err := common.FormValue(ctx)
	if err != nil {
		return nil, err
	}
	atoi, _ := strconv.Atoi(pid)

	// 入库保存
	picture := &model.Picture{
		Pid:          int64(atoi),
		PicName:      file.PicName,
		PicSize:      file.PicSize,
		PicWidth:     int32(file.PicWidth),
		PicHeight:    int32(file.PicHeight),
		PicScale:     float64(file.PicScale),
		PicFormat:    file.PicFormat,
		URL:          file.Url,
		Webp:         file.Webp,
		ThumbnailURL: file.ThumbnailUrl,
		SpaceID:      file.SpaceId,
		Ave:          file.Ave,
	}
	filenow, err := f.picture.SavePicture(ctx, picture)
	if err != nil {
		return nil, err
	}
	var tags []string
	if filenow.Tags != "" {
		err = json.Unmarshal([]byte(filenow.Tags), &tags)
		if err != nil {
			return nil, err
		}
	}
	return &v1.FileLoadPictureAndParseResponse{
		PicName:      filenow.PicName,
		PicSize:      filenow.PicSize,
		PicWidth:     int64(filenow.PicWidth),
		PicHeight:    int64(filenow.PicHeight),
		PicScale:     int64(file.PicScale),
		PicFormat:    filenow.PicFormat,
		Url:          filenow.URL,
		Webp:         filenow.Webp,
		ThumbnailUrl: filenow.ThumbnailURL,
		Id:           strconv.FormatInt(filenow.ID, 10),
		Pid:          strconv.FormatInt(filenow.Pid, 10),
		UserId:       strconv.FormatInt(filenow.UserID, 10),
		CreatedAt:    filenow.CreatedAt.String(),
		UpdatedAt:    filenow.UpdatedAt.String(),
		EditAt:       filenow.EditAt.String(),
		Category:     filenow.Category,
		Tags:         tags,
		Introduction: filenow.Introduction,
	}, nil
}
func (f *FileUploadService) UploadPictureByUrl(ctx context.Context, req *v1.UploadPictureByUrlRequest) (*v1.UploadPictureByUrlResponse, error) {
	atoi, err := strconv.Atoi(req.SpaceId)
	if err != nil {
		return nil, constant.ErrParams
	}
	file, err := f.oss.UploadPictureAndParseByUrl(ctx, &biz.PictureInfo{Url: req.Url, SpaceId: int64(atoi)}) // 上传并获取解析的图片信息
	if err != nil {
		return nil, err
	}
	// 入库保存
	picture := &model.Picture{
		PicName:      file.PicName,
		PicSize:      file.PicSize,
		PicWidth:     int32(file.PicWidth),
		PicHeight:    int32(file.PicHeight),
		PicScale:     float64(file.PicScale),
		PicFormat:    file.PicFormat,
		URL:          file.Url,
		Webp:         file.Webp,
		ThumbnailURL: file.ThumbnailUrl,
		SpaceID:      file.SpaceId,
	}
	filenow, err := f.picture.SavePicture(ctx, picture)
	if err != nil {
		return nil, err
	}
	var tags []string
	if filenow.Tags != "" {
		err = json.Unmarshal([]byte(filenow.Tags), &tags)
		if err != nil {
			return nil, err
		}
	}
	return &v1.UploadPictureByUrlResponse{
		PicName:      filenow.PicName,
		PicSize:      filenow.PicSize,
		PicWidth:     int64(filenow.PicWidth),
		PicHeight:    int64(filenow.PicHeight),
		PicScale:     int64(file.PicScale),
		PicFormat:    filenow.PicFormat,
		Url:          filenow.URL,
		Webp:         filenow.Webp,
		ThumbnailUrl: filenow.ThumbnailURL,
		Id:           strconv.FormatInt(filenow.ID, 10),
		Pid:          strconv.FormatInt(filenow.Pid, 10),
		UserId:       strconv.FormatInt(filenow.UserID, 10),
		CreatedAt:    filenow.CreatedAt.String(),
		UpdatedAt:    filenow.UpdatedAt.String(),
		EditAt:       filenow.EditAt.String(),
		Category:     filenow.Category,
		Tags:         tags,
		Introduction: filenow.Introduction,
	}, nil
}
