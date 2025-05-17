package biz

import (
	"context"
	"crypto/md5"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	util "dream_cloud_chart/pkg"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/patrickmn/go-cache"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/gocolly/colly/v2"
)

type PictureListCondition struct {
	Pid           string
	Category      string
	Tags          []string
	PicSize       int64
	PicWidth      int64
	PicHeight     int64
	PicScale      int64
	PicFormat     string
	SearchText    string
	Page          int32
	Size          int32
	PicName       string
	Introduction  string
	Ave           string
	ReviewStatus  int32
	SpaceId       int64
	StartEditTime time.Time
	EndEditTime   time.Time
}

type PictureRepo interface {
	Create(ctx context.Context, picture *model.Picture) (*model.Picture, error)
	Save(ctx context.Context, picture *model.Picture) (*model.Picture, error)
	Delete(ctx context.Context, id int64) error
	EditByID(ctx context.Context, picture *model.Picture) error
	EditList(ctx context.Context, ids []int64, picture *model.Picture) error
	FindList(ctx context.Context, ids []int64, condition *PictureListCondition) ([]*model.Picture, error)
	Count(ctx context.Context, condition *PictureListCondition) (int32, error)
	ListPage(ctx context.Context, condition *PictureListCondition) ([]*model.Picture, error)
	FindAll(ctx context.Context, condition *PictureListCondition) ([]*model.Picture, error)
	SetCache(ctx context.Context, key, pictures string) error
	UpdateById(ctx context.Context, picture *model.Picture) error
	FindById(ctx context.Context, pid int64) (*model.Picture, error)
	UpdateReview(ctx context.Context, picture *model.Picture) error
	SpaceUsageAllOrPublic(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceUsageCondition, error)
	SpaceUsageCategory(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceCategoryCondition, error)
	SpaceUsageTags(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceTagsCondition, error)
	SpacePictureSizeAnalyze(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]int32, error)
	SpacePictureUserAnalyze(ctx context.Context, queryAll bool, queryPublic bool, userid int64, timeDimension string) ([]*SpaceAnalyzeUserCondition, error)

	// cache
	ListPageCache(ctx context.Context, key string) ([]*model.Picture, error)
}

type PictureUseCase struct {
	pictureRepo PictureRepo
	spaceUser   SpaceUserRepo
	log         *log.Helper
	userUseCase *SysUserUseCase
	snow        *SnowflakeUseCase
	oss         *OssUseCase
	space       *SpaceUseCase
	tx          Transaction
	cache       *cache.Cache
	api         *ApiUseCase
	ai          *AiUseCase
}

func NewPictureUseCase(repo PictureRepo,
	oss *OssUseCase,
	space *SpaceUseCase,
	logger log.Logger,
	snow *SnowflakeUseCase,
	userUseCase *SysUserUseCase,
	tx Transaction,
	api *ApiUseCase,
	ai *AiUseCase,
	spaceUser SpaceUserRepo,
) *PictureUseCase {
	return &PictureUseCase{
		pictureRepo: repo,
		log:         log.NewHelper(logger),
		userUseCase: userUseCase,
		tx:          tx,
		snow:        snow,
		oss:         oss,
		space:       space,
		cache:       cache.New(5*time.Minute, 10*time.Minute),
		api:         api,
		ai:          ai,
		spaceUser:   spaceUser,
	}
}

// CheckPictureAuth 图片操作权限校验
func (p *PictureUseCase) CheckPictureAuth(ctx context.Context, picture *model.Picture) error {
	claim, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}

	// 公共空间 本人和管理员可操作
	if picture.SpaceID == 0 {
		// 不是管理员 还不是用户本人 无权限操作
		if claim.RoleKey != constant.RoleUser && claim.UserID != picture.UserID {
			return constant.ErrSpaceNotAuth
		}
	} else { // 私有空间 或团队空间
		// 获取空间信息
		find, err := p.space.SpaceFind(ctx, picture.SpaceID)
		if err != nil {
			return err
		}
		// 私有空间不是本人无法操作
		if find.SpaceType == constant.SpaceTypePrivate {
			if claim.UserID != picture.UserID {
				return constant.ErrSpaceNotAuth
			}
		} else if find.SpaceType == constant.SpaceTypeTeam { //团队空间
			userFind, err := p.spaceUser.SpaceUserFind(ctx, &SpaceUserCondition{UserId: claim.UserID, SpaceId: picture.SpaceID})
			if err != nil {
				return err
			}
			// 没找到该用户 或者用户权限不为管理员或编辑无权限操作
			if userFind == nil || userFind.SpaceRole == constant.SpaceRoleReview {
				return constant.ErrSpaceNotAuth
			}
			return nil
		}
	}
	return nil
}

func (p *PictureUseCase) CreatePicture(ctx context.Context, picture *model.Picture) (*model.Picture, error) {
	p.log.WithContext(ctx).Infof("CreatePicture:%v", picture)
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	picture.UserID = claims.UserID
	picture.CreatedAt = time.Now()
	picture.UpdatedAt = time.Now()
	return p.pictureRepo.Create(ctx, picture)
}
func (p *PictureUseCase) SavePicture(ctx context.Context, picture *model.Picture) (*model.Picture, error) {
	p.log.WithContext(ctx).Infof("CreatePicture:%v", picture)
	//获取登录用户信息
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	// 更新 or 新增
	if picture.Pid == 0 { // 新增
		picture.Pid = p.snow.GenOnlyId()
		picture.CreatedAt = now
	} else {
		// 更新
		oldPicture, err := p.pictureRepo.FindById(ctx, picture.Pid)
		if err != nil {
			return nil, err
		}
		// 删除旧的存储中的文件
		go func(oldPicture *model.Picture) {
			// 不删除原图 保留数据记录
			_ = p.oss.DeleteFile(ctx, oldPicture.Webp)
			_ = p.oss.DeleteFile(ctx, oldPicture.ThumbnailURL)
		}(oldPicture)
	}
	// 管理员上传直接通过
	if claims.RoleID == constant.Admin || claims.RoleID == constant.Manage {
		picture.ReviewStatus = constant.Pass
		picture.ReviewMessage = "管理员自动通过"
		picture.ReviewerID = claims.UserID
	} else if picture.SpaceID == 0 { // 公共图库 需要审核
		// 用户上传 需要审核
		picture.ReviewStatus = constant.Reviewing
		picture.ReviewMessage = "待审核"
	} else {
		// 用户上传至私人图库 无需审核
		picture.ReviewStatus = constant.Pass
		picture.ReviewMessage = "个人图库自动通过"
	}
	picture.UserID = claims.UserID
	picture.ReviewAt = now
	picture.UpdatedAt = now
	picture.EditAt = now
	var pictureNow *model.Picture
	if err = p.tx.Transaction(ctx, func(ctx context.Context) error {
		// 保存图片信息
		if pictureNow, err = p.pictureRepo.Save(ctx, picture); err != nil {
			return err
		}
		// 公共空间无需更新额度
		if pictureNow.SpaceID == 0 {
			return nil
		}
		// 保存成功则更新空间额度
		if err = p.space.SpaceUpdateFromPicture(ctx, &model.Space{
			ID:         pictureNow.SpaceID,
			TotalCount: 1,
			TotalSize:  pictureNow.PicSize,
		}); err != nil {
			return constant.ErrSpaceCapacityUpdate
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return pictureNow, nil
}

// SaveBatchPicture 保存抓取的图片 因为获取到尚未添加信息 故先保存 不通过审核
func (p *PictureUseCase) SaveBatchPicture(ctx context.Context, picture *model.Picture) (*model.Picture, error) {
	p.log.WithContext(ctx).Infof("CreatePicture:%v", picture)
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if picture.Pid == 0 {
		picture.UserID = claims.UserID
		picture.Pid = p.snow.GenOnlyId()
	}
	now := time.Now()
	// 尚未添加信息 需要审核
	picture.ReviewStatus = constant.Pass
	picture.ReviewMessage = "管理员审核自动通过"
	picture.ReviewAt = now
	picture.CreatedAt = now
	picture.UpdatedAt = now
	picture.EditAt = now
	return p.pictureRepo.Save(ctx, picture)
}

func (p *PictureUseCase) ListPage(ctx context.Context, req *PictureListCondition) (pictures []*model.Picture, total int32, err error) {
	if err := p.space.CheckAuthSpace(ctx, req.SpaceId, false); err != nil {
		return nil, 0, err
	}
	total, err = p.pictureRepo.Count(ctx, req)
	if err != nil {
		return
	}
	pictures, err = p.pictureRepo.ListPage(ctx, req)
	return
}

func (p *PictureUseCase) DeletePicture(ctx context.Context, pid int64) error {
	p.log.WithContext(ctx).Infof("PictureDelete:%v", pid)
	oldPicture, err := p.pictureRepo.FindById(ctx, pid)
	if err != nil {
		return err
	}
	// 图片操作权限校验
	if err = p.CheckPictureAuth(ctx, oldPicture); err != nil {
		return err
	}

	if err = p.tx.Transaction(ctx, func(ctx context.Context) error {
		if err := p.pictureRepo.Delete(ctx, oldPicture.Pid); err != nil {
			return err
		}
		// 公共空间无需更新
		if oldPicture.SpaceID == 0 {
			// 原始文件删除并且空间得以更新 删除存储中的文件缩略图和webp
			go func(oldPicture *model.Picture) {
				// 不删除原图 保留记录
				_ = p.oss.DeleteFile(ctx, oldPicture.Webp)
				_ = p.oss.DeleteFile(ctx, oldPicture.ThumbnailURL)
			}(oldPicture)
			return nil
		}
		// 释放空间额度
		if err := p.space.SpaceUpdate(ctx, &model.Space{
			ID:         oldPicture.SpaceID,
			TotalCount: -1,
			TotalSize:  -oldPicture.PicSize,
		}); err != nil {
			return err
		}
		go func(oldPicture *model.Picture) {
			// 不删除原图 保留记录
			_ = p.oss.DeleteFile(ctx, oldPicture.Webp)
			_ = p.oss.DeleteFile(ctx, oldPicture.ThumbnailURL)
		}(oldPicture)
		return nil
	}); err != nil {
		return err
	}

	return nil
}

// EditPicture 用户编辑可用
func (p *PictureUseCase) EditPicture(ctx context.Context, req *v1.PictureEditRequest) error {
	p.log.WithContext(ctx).Infof("PictureEdit:%v", req)
	atoi, _ := strconv.Atoi(req.Pid)
	oldPicture, err := p.pictureRepo.FindById(ctx, int64(atoi))
	if err = p.CheckPictureAuth(ctx, oldPicture); err != nil {
		return err
	}
	marshal, err := json.Marshal(req.Tags)
	if err != nil {
		return constant.ErrParams
	}
	oldPicture.Tags = string(marshal)
	oldPicture.PicName = req.PicName
	oldPicture.Introduction = req.Introduction
	oldPicture.Category = req.Category
	oldPicture.EditAt = time.Now()
	return p.pictureRepo.EditByID(ctx, oldPicture)
}

// UpdatePicture 管理员使用
func (p *PictureUseCase) UpdatePicture(ctx context.Context, req *v1.PictureUpdateRequest) error {
	p.log.WithContext(ctx).Infof("PictureEdit:%v", req)
	atoi, _ := strconv.Atoi(req.Pid)
	marshal, err := json.Marshal(req.Tags)
	if err != nil {
		return constant.ErrParams
	}
	return p.pictureRepo.UpdateById(ctx, &model.Picture{
		Pid:          int64(atoi),
		PicName:      req.PicName,
		Introduction: req.Introduction,
		Category:     req.Category,
		Tags:         string(marshal),
		EditAt:       time.Now(),
	})
}

// FindByIdPicture 根据id搜索
func (p *PictureUseCase) FindByIdPicture(ctx context.Context, condition *PictureListCondition) (*model.Picture, error) {
	atoi, err := strconv.Atoi(condition.Pid)
	if err != nil {
		return nil, constant.ErrParams
	}
	picture, err := p.pictureRepo.FindById(ctx, int64(atoi))
	if err != nil {
		return nil, constant.ErrNotFound
	}
	// 不是公共图库
	if picture.SpaceID != 0 {
		if err = p.CheckPictureAuth(ctx, picture); err != nil {
			return nil, err
		}
	}
	return picture, err
}

// ReviewPicture 图片审核仅限管理员
func (p *PictureUseCase) ReviewPicture(ctx context.Context, picture *model.Picture) error {
	if picture.ReviewStatus == constant.Reviewing {
		return constant.ErrPictureReview
	}
	fromContext, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	if picture.ReviewStatus == constant.Pass {
		picture.ReviewMessage = "审核通过"
	}
	if picture.ReviewStatus == constant.Reject {
		picture.ReviewMessage = "审核未通过"
	}
	picture.ReviewerID = fromContext.UserID
	picture.ReviewAt = time.Now()
	return p.pictureRepo.UpdateReview(ctx, picture)
}

// BatchPicture 爬虫爬取图片
func (p *PictureUseCase) BatchPicture(ctx context.Context, req *v1.PictureUploadByBatchRequest) (int32, error) {
	//抓取内容 这个网站不容易被封
	fetchUrl := fmt.Sprintf("https://cn.bing.com/images/async?q=%s&mmasync=1", req.SearchText)
	//解析tag
	var tags string
	if len(req.Tags) != 0 {
		bytes, err := json.Marshal(req.Tags)
		tags = string(bytes)
		if err != nil {
			return 0, constant.ErrParams
		}
	}
	//解析内容
	c := colly.NewCollector()
	// 限制并发和延迟（避免被封）
	err := c.Limit(&colly.LimitRule{
		DomainGlob:  "*bing.com*",
		Parallelism: 2,
		Delay:       1 * time.Second,
	})
	if err != nil {
		return 0, err
	}
	// 3. 图片计数器
	var downloadedCount int
	maxDownload := int(req.Count) // 从请求参数获取最大下载数量

	// 4. 解析图片元素 对于我们遇到的每一个goquerySelector元素 都会进入一次循环 直到全部元素遍历完毕
	c.OnHTML("img.mimg", func(e *colly.HTMLElement) {
		// 全部下载完毕 停止解析
		if downloadedCount >= maxDownload {
			return
		}
		// src获取到的一般是缩略图 源地址高清图请将对于我们遇到的每一个goquerySelector元素设置为a.iusc 从murl中获取源地址高清图
		//imgM := e.Attr("m")
		//var data map[string]interface{}
		//err := json.Unmarshal([]byte(imgM), &data)
		//murl := data["murl"]
		//p.log.Infof("murl:%s", murl)

		// 对路径进行处理	防止转义或者与对象存储产生冲突 以及确保获取完整图片内容
		imgUrl := e.Attr("src")
		if imgUrl == "" {
			imgUrl = e.Attr("data-src")
		}
		p.log.Infof("imgUrl Original:%s", imgUrl)
		// 去除链接参数
		markIndex := strings.Index(imgUrl, "?")
		if markIndex > 0 { // 防止下标越界
			imgUrl = imgUrl[:markIndex]
		}
		p.log.Infof("imgUrl:%s", imgUrl)
		// 处理相对路径
		if !strings.HasPrefix(imgUrl, "http") {
			imgUrl = "https:" + imgUrl
		}
		// 流式传输
		////  下载图片
		//resp, err := http.Get(imgUrl)
		//if err != nil {
		//	p.log.Errorf("下载图片失败: %v, URL: %s", err, imgUrl)
		//	return
		//}
		//defer resp.Body.Close()
		//
		////  获取图片内容
		//imgData, err := io.ReadAll(resp.Body)
		//if err != nil {
		//	p.log.Errorf("读取图片数据失败: %v", err)
		//	return
		//}

		// 5. 获取文件名
		fileName := filepath.Base(imgUrl)
		if !strings.HasSuffix(strings.ToLower(fileName), ".jpg") &&
			!strings.HasSuffix(strings.ToLower(fileName), ".jpeg") &&
			!strings.HasSuffix(strings.ToLower(fileName), ".png") {
			fileName = fmt.Sprintf("%d_%s.jpg", time.Now().Unix(), req.SearchText)
		}
		// 6. 上传cos
		//pictureInfo, err := p.oss.UploadFileBytes(ctx, imgData)
		pictureInfo, err := p.oss.UploadPictureAndParseByUrl(ctx, &PictureInfo{Url: imgUrl})
		if err != nil {
			p.log.Errorf("上传图片失败: %v", err)
			return
		}
		// 7. 保存图片数据到数据库 可以优化为批量插入 但是因为此方法仅限管理员使用 没有任何并发量 故可以等待
		_, err = p.SaveBatchPicture(ctx, &model.Picture{
			URL:          pictureInfo.Url,
			Webp:         pictureInfo.Webp,
			ThumbnailURL: pictureInfo.ThumbnailUrl,
			PicName:      fmt.Sprintf("%s%d", req.SearchText, downloadedCount+1),
			PicSize:      pictureInfo.PicSize,
			PicWidth:     int32(pictureInfo.PicWidth),
			PicHeight:    int32(pictureInfo.PicHeight),
			PicScale:     float64(pictureInfo.PicScale),
			PicFormat:    pictureInfo.PicFormat,
			Category:     req.Category,
			Tags:         tags,
			Introduction: req.Introduction,
		})
		if err != nil {
			p.log.Errorf("保存图片失败: %v", err)
			return
		}
		downloadedCount++
		p.log.Infof("成功下载并上传第 %d/%d 张图片: %s", downloadedCount, maxDownload, pictureInfo.Url)
	})
	// 8. 错误处理
	c.OnError(func(r *colly.Response, err error) {
		p.log.Errorf("请求失败: %v, URL: %s", err, r.Request.URL)
	})
	// 9. 开始爬取
	err = c.Visit(fetchUrl)
	if err != nil {
		return 0, constant.ErrUrlNotFound
	}
	// 10. 等待所有异步请求完成
	c.Wait()
	//返回成功下载图片数量
	return int32(downloadedCount), nil
}

// ListPageCache 批量获取文件 缓存
func (p *PictureUseCase) ListPageCache(ctx context.Context, req *PictureListCondition) (pictures []*model.Picture, total int32, err error) {
	req.ReviewStatus = constant.Pass // 强制只查询已审核图片

	// 1. 构造缓存Key MD5哈希请求参数可以减少key的长度
	marshal, err := json.Marshal(req)
	if err != nil {
		return nil, 0, constant.ErrParams
	}
	redisKey := fmt.Sprintf("%s%x", constant.RedisPictureList, md5.Sum(marshal))
	total, err = p.pictureRepo.Count(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	// 2. 尝试从一级缓存(本地)获取
	// 五分钟的缓存 10分钟清理一过期数据
	if pictures, found := p.cache.Get(redisKey); found {
		return pictures.([]*model.Picture), total, nil
	}
	// 3. 一级缓存未命中，尝试从二级缓存(分布式缓存)获取
	if pictures, err := p.pictureRepo.ListPageCache(ctx, redisKey); err == nil && pictures != nil {
		// 二级缓存命中，返回结果 并且更新一级缓存
		p.cache.Set(redisKey, pictures, cache.DefaultExpiration)
		return pictures, total, err
	}
	// 4. 多级缓存均未命中，查询数据库
	pictures, _, err = p.ListPage(ctx, req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: 查询失败", constant.ErrParams)
	}

	// 4. 异步更新多级缓存（忽略错误）
	go func() {
		if picturesJson, err := json.Marshal(pictures); err == nil {
			p.cache.Set(redisKey, pictures, cache.DefaultExpiration)
			_ = p.pictureRepo.SetCache(ctx, redisKey, string(picturesJson))
		}
	}()

	// 5. 返回结果
	return pictures, total, err
}

// PictureSearchByPicture 以图搜图
func (p *PictureUseCase) PictureSearchByPicture(ctx context.Context, url string) ([]*ImageSearchResult, error) {
	return p.api.GetImageList(ctx, url)
}

func (p *PictureUseCase) ListPageByColor(ctx context.Context, req *PictureListCondition) ([]*model.Picture, int32, error) {
	if err := p.space.CheckAuthSpace(ctx, req.SpaceId, false); err != nil {
		return nil, 0, err
	}
	pictures, err := p.pictureRepo.FindAll(ctx, req)
	type colorSimilarity struct {
		Picture    *model.Picture
		Similarity float64
	}
	var colorSimilarities []colorSimilarity
	for _, picture := range pictures {
		if picture.Ave == "" { //无颜色的图片 不参与排列
			continue
		}
		colorSum, err := util.CalculateSimilarityHex(req.Ave, picture.Ave)
		if err != nil { // 颜色计算出现问题 跳过该数据
			continue
		}
		colorSimilarities = append(colorSimilarities, colorSimilarity{
			Picture:    picture,
			Similarity: colorSum,
		})
	}
	// 按照相似度降序排序
	sort.Slice(colorSimilarities, func(i, j int) bool {
		return colorSimilarities[i].Similarity > colorSimilarities[j].Similarity
	})
	// 只去前12条数据
	limit := 12
	if len(colorSimilarities) < limit {
		limit = len(colorSimilarities)
	}
	var result []*model.Picture
	for i := 0; i < limit; i++ {
		result = append(result, colorSimilarities[i].Picture)
	}
	return result, int32(len(pictures)), err
}
func (p *PictureUseCase) ListEdit(ctx context.Context, ids []int64, req *PictureListCondition) error {
	if err := p.space.CheckAuthSpace(ctx, req.SpaceId, false); err != nil {
		return err
	}
	marshal, _ := json.Marshal(req.Tags)
	tags := string(marshal)
	return p.pictureRepo.EditList(ctx, ids, &model.Picture{
		Category: req.Category,
		Tags:     tags,
		SpaceID:  req.SpaceId,
		PicName:  req.PicName,
	})
}

// ListEditBatch 大批量更新数据 (1000条以上)
func (p *PictureUseCase) ListEditBatch(ctx context.Context, ids []int64, req *PictureListCondition) error {
	if err := p.space.CheckAuthSpace(ctx, req.SpaceId, false); err != nil {
		return err
	}
	marshal, _ := json.Marshal(req.Tags)
	tags := string(marshal)
	batchSize := 100 //每批最多处理100条数据
	workers := (len(ids) + batchSize - 1) / batchSize
	// 创建工作通道 每个通道只发送100条数据
	idChan := make(chan []int64, workers)
	// 用于接收每个协程的错误
	errChan := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range idChan {
				select {
				case <-ctx.Done(): //主动终止
					errChan <- ctx.Err()
					return
				default:
					err := p.pictureRepo.EditList(ctx, id, &model.Picture{
						Category: req.Category,
						Tags:     tags,
						SpaceID:  req.SpaceId,
						PicName:  req.PicName,
					})
					errChan <- err
				}
			}
		}()
	}
	// 分批发送数据
	for i := 0; i < workers; i++ {
		// 计算当前批处理的起始和结束索引 防止下标越界
		start := i * batchSize
		end := min(start+batchSize, len(ids))
		select {
		case idChan <- ids[start:end]:
		case <-ctx.Done():
			break
		}
	}
	// 发送完毕立刻关闭通道释放资源
	close(idChan)

	// 收集错误
	var errs []error
	go func() {
		// 等待任务结束 结束后立刻关闭通道
		wg.Wait()
		close(errChan)
	}()

	for err := range errChan {
		if err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		p.log.Errorf("批量更新失败: %v", errs)
		return errs[0]
	}
	return nil
}

// CreateOutPaintingTask 创建图片扩展任务
func (p *PictureUseCase) CreateOutPaintingTask(ctx context.Context, req *v1.PictureCreateOutPaintingTaskRequest) (string, error) {
	atoi, err := strconv.Atoi(req.Pid)
	if err != nil {
		return "", constant.ErrParams
	}
	picture, err := p.pictureRepo.FindById(ctx, int64(atoi))
	if err != nil {
		return "", err
	}
	return p.ai.CreateImageOutPaintingTask(ctx, &ImageOutPaintingCondition{
		ImageUrl: &v1.Input{
			ImageUrl: picture.URL,
		},
		Parameters: req.Parameters,
	})
}

// GetPaintingTask 获取扩展任务结果
func (p *PictureUseCase) GetPaintingTask(ctx context.Context, taskId string) (int32, string, error) {
	task, err := p.ai.GetImageOutPaintingTask(ctx, taskId)
	if err != nil {
		return 2, "", err //失败返回 2 不在轮询
	}
	if task == nil {
		return 1, "", nil // 进行中 继续轮询
	}
	// 成功返回 0
	return 0, task.Output.OutputImageUrl, nil
}

// SpaceUsageAllOrPublic 获取空间使用情况
func (p *PictureUseCase) SpaceUsageAllOrPublic(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceUsageCondition, error) {
	return p.pictureRepo.SpaceUsageAllOrPublic(ctx, queryAll, queryPublic, spaceId)
}

// SpaceUsageCategory 获取空间使用情况
func (p *PictureUseCase) SpaceUsageCategory(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceCategoryCondition, error) {
	return p.pictureRepo.SpaceUsageCategory(ctx, queryAll, queryPublic, spaceId)
}

// SpaceUsageTags 获取空间标签使用情况
func (p *PictureUseCase) SpaceUsageTags(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]*SpaceTagsCondition, error) {
	return p.pictureRepo.SpaceUsageTags(ctx, queryAll, queryPublic, spaceId)
}

// SpacePictureSizeAnalyze 获取空间标签使用情况
func (p *PictureUseCase) SpacePictureSizeAnalyze(ctx context.Context, queryAll bool, queryPublic bool, spaceId int64) ([]int32, error) {
	return p.pictureRepo.SpacePictureSizeAnalyze(ctx, queryAll, queryPublic, spaceId)
}

// SpaceUserAnalyze 获取用户上传行为情况
func (p *PictureUseCase) SpaceUserAnalyze(ctx context.Context, queryAll bool, queryPublic bool, userid int64, timeDimension string) ([]*SpaceAnalyzeUserCondition, error) {
	return p.pictureRepo.SpacePictureUserAnalyze(ctx, queryAll, queryPublic, userid, timeDimension)
}
