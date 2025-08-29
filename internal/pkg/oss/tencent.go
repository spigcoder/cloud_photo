package oss

import (
	"bytes"
	"context"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/pkg/common/constant"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/asaskevich/govalidator"
	"github.com/go-kratos/kratos/v2/log"
	_ "golang.org/x/image/webp"

	"github.com/tencentyun/cos-go-sdk-v5"
)

type tencentClient struct {
	log    *log.Helper
	client *cos.Client
	snow   *biz.SnowflakeUseCase
}

// FileSize 允许最大文件大小
var fileSize int64

// filepath公共上传路径
var filePath string

// Filetype 允许文件类型 临时定义 具体定义在config文件中
var filetype = []string{"jpeg", "jpg", "svg", "png", "webp"}

// 其他服务器返回的类型
var fileAllow = []string{"image/jpeg", "image/jpg", "image/svg", "image/png", "image/webp"}

// 上传文件后的文章路径示例 https://bucket-name.cos.ap-xxx.myqcloud.com/2025-04-13/21:15:20_200156238581760.jpg

// newTencentClient 腾讯云cos初始化
func newTencentClient(log *log.Helper, conf *conf.Oss, snow *biz.SnowflakeUseCase) (*tencentClient, error) {
	// 初始化要求文件大小
	fileSize = conf.Filesize * 1024 * 1024
	// 初始化类型需求
	filetype = conf.Filetype
	// 初始化路径
	filePath = fmt.Sprintf("https://%s.cos.%s.myqcloud.com",
		conf.Tencent.Bucket,
		conf.Tencent.Region)
	// 初始化桶
	u, _ := url.Parse(filePath)
	b := &cos.BaseURL{BucketURL: u}
	//永久密钥
	return &tencentClient{
		log: log,
		client: cos.NewClient(b, &http.Client{
			Transport: &cos.AuthorizationTransport{
				SecretID:  conf.Tencent.AccessKeyId,     // 用户的 SecretId，建议使用子账号密钥，授权遵循最小权限指引，降低使用风险。子账号密钥获取可参考 https://cloud.tencent.com/document/product/598/37140
				SecretKey: conf.Tencent.AccessKeySecret, // 用户的 SecretKey，建议使用子账号密钥，授权遵循最小权限指引，降低使用风险。子账号密钥获取可参考 https://cloud.tencent.com/document/product/598/37140
			},
		}),
		snow: snow,
	}, nil
}

// FileFormatValid 文件格式校验，并生层在tecent的存储路径
func (t *tencentClient) validFileFormat(condition *biz.PictureUploadCondition, target string, allows []string) (string, error) {
	// 校验成功 生成文件路径前缀 /年月日/时分秒_id.后缀
	for _, allow := range allows {
		if allow == target {
			// 找到符合类型 构建文件完整路径
			// 年月日
			day := strings.ReplaceAll(time.Now().Format(time.DateTime), " ", "/") //去除空格
			// 时分秒
			second := strings.ReplaceAll(time.Now().Format(time.TimeOnly), ":", "_")
			// 生成id区别文件内容
			id := t.snow.GenOnlyId()
			//生成新的图片名称 部分格式名为 image/xxx 我们拆出后缀在使用
			split := strings.Split(target, "/")
			var fileName string
			if len(split) == 2 { // 如果format为 image/xxx 格式
				fileName = second + "_" + strconv.Itoa(int(id)) + "." + split[1]
			} else {
				fileName = second + "_" + strconv.Itoa(int(id)) + "." + target
			}
			// 返回图片要存放的的文件夹以及文件名
			path := fmt.Sprintf("/%d/%s/%s", condition.SpaceId, day, fileName)
			return path, nil
		}
	}
	return "", constant.ErrFileType
}

// validFile 文件校验
func (t *tencentClient) validFile(condition *biz.PictureUploadCondition, file *multipart.FileHeader) (path string, err error) {
	if file.Size > fileSize {
		return "", constant.ErrFileSize
	}
	split := strings.Split(file.Filename, ".")
	last := len(split) - 1
	format, err := t.validFileFormat(condition, split[last], filetype)
	//  文件验完毕也没有发现符合type 报错
	if err != nil {
		return "", err
	}
	return format, nil
}

// validFileUrl 文件路径校验 返回文件路径 文件格式 文件名 文件大小
func (t *tencentClient) validFileUrl(condition *biz.PictureUploadCondition, fileUrl string) (path string, size int64, err error) {
	// 非空 以及 url格式以及合法性以及协议问题(url格式问题) 但是无法保证url一定存在
	govalidator.SetFieldsRequiredByDefault(false) // 允许添加参数
	if fileUrl == "" || !govalidator.IsURL(fileUrl) {
		return "", 0, constant.ErrPictureUrlExits
	}
	// 发送head请求 校验数据 获取文件信息 head请求不会下载源文件
	// head 请求不一定能成功 可能服务器本身就不允许发送head请求
	req, err := http.NewRequestWithContext(context.Background(), http.MethodHead, fileUrl, nil)
	if err != nil {
		return "", 0, constant.ErrPictureUrlExits
	}
	// 发送请求（可设置超时）
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, constant.ErrPictureUrlExits
	}
	// 资源释放
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(resp.Body)
	//请求失败 根据文件路径获取文件名
	if resp.StatusCode != 200 {
		path, err = t.validFileFormat(condition, strings.Split(strings.Split(fileUrl, "?")[0], ".")[4], fileAllow)
		return path, 0, nil
	}
	// 请求成功 校验文件
	contentType := resp.Header.Get("Content-Type")
	// 校验大小
	aito, err := strconv.Atoi(resp.Header.Get("Content-Length"))
	if err != nil || int64(aito) > fileSize {
		return "", 0, constant.ErrPictureUrlExits
	}
	// 校验格式
	path, err = t.validFileFormat(condition, contentType, fileAllow)
	if err != nil {
		return "", 0, constant.ErrFileType
	}
	return path, int64(aito), nil
}

// validFileBytes 字节流文件校验
func (t *tencentClient) validFileBytes(condition *biz.PictureUploadCondition, fileBytes []byte) (*biz.PictureInfo, error) {
	size := int64(len(fileBytes))
	if size > fileSize {
		return nil, constant.ErrFileSize
	}
	// 2. 从字节流创建Reader
	fileReader := bytes.NewReader(fileBytes)
	decode, format, err := image.Decode(fileReader)
	if err != nil {
		return nil, err
	}
	path, err := t.validFileFormat(condition, format, filetype)
	if err != nil {
		return nil, err
	}
	//返回文件信息
	return &biz.PictureInfo{
		Url:       path, // 此处未返回全称 需要拼接
		PicName:   strings.Split(path, "/")[1],
		PicSize:   size,
		PicWidth:  int64(int32(decode.Bounds().Dx())),
		PicHeight: int64(int32(decode.Bounds().Dy())),
		PicScale:  float32(decode.Bounds().Dx() * 1.0 / decode.Bounds().Dy()),
		PicFormat: format,
	}, nil
}

//以上所有的内容，除了validURL需要发送HTTP请求来验证当前url是否合法之外，区域的校验就是为了做一件事
//-- 判断当前上传的照片是否符合对应的后缀，以及文件的大小是否超出我们设置的文件大小的最大值

// UploadFile 上传文件
func (t *tencentClient) UploadFile(ctx context.Context, condition *biz.PictureUploadCondition, file *multipart.FileHeader) (string, error) {
	path, err := t.validFile(condition, file)
	if err != nil {
		return "", err
	}
	fileOpen, err := file.Open()
	if err != nil {
		return "", err
	}
	defer func(fileOpen multipart.File) {
		err := fileOpen.Close()
		if err != nil {
			return
		}
	}(fileOpen)
	// 上传文件
	_, err = t.client.Object.Put(ctx, path, fileOpen, nil)
	if err != nil {
		return "", err
	}
	//返回可使用路径
	return filePath + path, nil
}

// UploadFileBytes 字节流上传文件
func (t *tencentClient) UploadFileBytes(ctx context.Context, condition *biz.PictureUploadCondition, fileBytes []byte) (*biz.PictureInfo, error) {
	// 2. 从字节流创建Reader
	fileReader := bytes.NewReader(fileBytes)
	//我的思考：这个过程可不可以异步执行：不可以，因为我们首先要保证我们上传的文件的格式是正确的，然后才可以上传
	validFileBytes, err := t.validFileBytes(condition, fileBytes)
	if err != nil {
		return nil, err
	}
	_, err = t.client.Object.Put(ctx, validFileBytes.Url, fileReader, nil)
	if err != nil {
		return nil, err
	}
	//拼接全程
	validFileBytes.Url = filePath + validFileBytes.Url
	//返回可使用路径
	return validFileBytes, nil
}

// DownLoadFile 字节流下载文件
func (t *tencentClient) DownLoadFile(ctx context.Context, key string) ([]byte, error) {
	// 1. 响应体获取对象
	resp, err := t.client.Object.Get(ctx, key, nil)
	if err != nil {
		return nil, err
	}
	// 获取到字节流对象
	bs, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	err = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	return bs, nil
}

// UploadPictureAndParse 上传图像并解析图像
func (t *tencentClient) UploadPictureAndParse(ctx context.Context, condition *biz.PictureUploadCondition, file *multipart.FileHeader) (*biz.PictureInfo, error) {
	path, err := t.validFile(condition, file)
	if err != nil {
		return nil, err
	}
	// 获取图片文件
	fileOpen, err := file.Open()
	if err != nil {
		return nil, err
	}
	// 关闭文件流
	defer func(fileOpen multipart.File) {
		err := fileOpen.Close()
		if err != nil {
			return
		}
	}(fileOpen)

	// 处理图片上传路径
	split := strings.Split(path, ".") // 分割路径与原始文件格式
	// 生成对应格式路径
	pathWebp := split[0] + ".webp"
	pathThumbnail := split[0] + "_thumbnail" + "." + split[1]
	// 定制规格同时保存原图与缩略图以及压缩图 开始上传压缩图
	pic := &cos.PicOperations{
		IsPicInfo: 1, // 是否返回原图信息 0默认不 1返回
		Rules: []cos.PicOperationsRules{
			{
				FileId: pathWebp,                 // 保存路径
				Rule:   "imageMogr2/format/webp", // 转换格式 webp
			},
			{
				FileId: pathThumbnail,                                        // 保存路径
				Rule:   fmt.Sprintf("imageMogr2/thumbnail/%dx%d>", 128, 128), // 转换格式缩略图
			},
		},
	}
	opt := &cos.ObjectPutOptions{
		ACLHeaderOptions: nil,
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			XOptionHeader: &http.Header{},
		},
	}
	opt.XOptionHeader.Add("Pic-Operations", cos.EncodePicOperations(pic))
	// 同时上传三种图片 Put函数本身就上传了一次原图
	//_, err = t.client.Object.Put(ctx, path, fileOpen, opt)
	res, _, err := t.client.CI.Put(ctx, path, fileOpen, opt)
	if err != nil {
		// 压缩图上传失败 仍然使用原图
		t.log.Error(err)
		return nil, err
	}
	return &biz.PictureInfo{
		Url:          filePath + path,
		PicName:      strings.Split(path, "/")[2],
		PicSize:      file.Size,
		PicWidth:     int64(res.OriginalInfo.ImageInfo.Width),
		PicHeight:    int64(res.OriginalInfo.ImageInfo.Height),
		PicScale:     float32(res.OriginalInfo.ImageInfo.Width) / float32(res.OriginalInfo.ImageInfo.Height),
		PicFormat:    res.OriginalInfo.ImageInfo.Format,
		Webp:         filePath + pathWebp,
		ThumbnailUrl: filePath + pathThumbnail,
		Ave:          res.OriginalInfo.ImageInfo.Ave,
	}, nil
}

// UploadPictureByUrl 通过路径上传文件
func (t *tencentClient) UploadPictureByUrl(ctx context.Context, condition *biz.PictureUploadCondition, fileUrl string) (*biz.PictureInfo, error) {
	path, size, err := t.validFileUrl(condition, fileUrl)
	if err != nil {
		return nil, err
	}
	fileOpen, err := DownloadToMultipartFile(fileUrl)
	if err != nil {
		t.log.Error(err)
		if errors.Is(err, constant.ErrFileSize) {
			return nil, err
		}
		return nil, constant.ErrFileDownload
	}
	// 关闭文件流
	defer func(fileOpen multipart.File) {
		err := fileOpen.Close()
		if err != nil {
			return
		}
	}(fileOpen)

	// 获取图片信息与图片格式
	//decode, format, err := image.Decode(fileOpen)
	//_, err = fileOpen.Seek(0, io.SeekStart) // 重置文件指针 因为 image.Decode(fileOpen)以将文件读取完
	// 处理图片上传路径
	split := strings.Split(path, ".")
	pathWebp := split[0] + ".webp"
	pathThumbnail := split[0] + "_thumbnail" + "." + split[1]
	// 定制规格同时保存原图与缩略图以及压缩图 开始上传压缩图
	pic := &cos.PicOperations{
		IsPicInfo: 0, // 是否返回原图信息 0默认不 1返回
		Rules: []cos.PicOperationsRules{
			{
				FileId: pathWebp,                 // 保存路径
				Rule:   "imageMogr2/format/webp", // 转换格式 webp
			},
			{
				FileId: pathThumbnail,                                        // 保存路径
				Rule:   fmt.Sprintf("imageMogr2/thumbnail/%dx%d>", 128, 128), // 转换格式缩略图
			},
		},
	}
	opt := &cos.ObjectPutOptions{
		ACLHeaderOptions: nil,
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			XOptionHeader: &http.Header{},
		},
	}
	opt.XOptionHeader.Add("Pic-Operations", cos.EncodePicOperations(pic))
	// 同时上传三种图片 Put函数本身就上传了一次原图
	res, _, err := t.client.CI.Put(ctx, path, fileOpen, opt)
	if err != nil {
		// 压缩图上传失败 仍然使用原图
		t.log.Error(err)
		return nil, err
	}
	return &biz.PictureInfo{
		Url:          filePath + path,
		PicName:      strings.Split(path, "/")[2],
		PicSize:      size,
		PicWidth:     int64(res.ProcessResults[0].Width),
		PicHeight:    int64(res.ProcessResults[0].Height),
		PicScale:     float32(res.ProcessResults[0].Width) / float32(res.ProcessResults[0].Height),
		PicFormat:    res.ProcessResults[0].Format,
		Webp:         filePath + pathWebp,
		ThumbnailUrl: filePath + pathThumbnail,
		Ave:          res.OriginalInfo.ETag,
	}, nil
}

// DownloadToMultipartFile 下载文件并返回 multipart.File 接口对象
func DownloadToMultipartFile(url string) (multipart.File, error) {
	// 发送 HTTP 请求
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, err
	}
	// 校验大小
	aito, err := strconv.Atoi(resp.Header.Get("Content-Length"))
	if int64(aito) > fileSize {
		return nil, constant.ErrFileSize
	}
	// 创建临时文件 os Operating System 用于与操作系统交互
	tmpFile, err := os.CreateTemp("", "downloaded-*")
	if err != nil {
		return nil, err
	}

	// 将内容写入临时文件
	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		err := tmpFile.Close()
		if err != nil {
			return nil, err
		}
		err = os.Remove(tmpFile.Name())
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// 重置文件指针到开头（便于后续读取）
	_, err = tmpFile.Seek(0, io.SeekStart)
	if err != nil {
		err := tmpFile.Close()
		if err != nil {
			return nil, err
		}
		err = os.Remove(tmpFile.Name())
		if err != nil {
			return nil, err
		}
		return nil, err
	}
	return tmpFile, nil
}

func (t *tencentClient) DeleteFile(ctx context.Context, key string) error {
	_, err := t.client.Object.Delete(ctx, key)
	if err != nil {
		t.log.Error(err)
		return err
	}
	return nil
}
