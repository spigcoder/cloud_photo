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
	"math/rand"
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
	ClearCacheByPattern(ctx context.Context, pattern string) error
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
		if claim.RoleKey != constant.SpaceAdmin && claim.UserID != picture.UserID {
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
		defer func() {
			// 使用新的context避免原始ctx被取消导致Redis操作失败
			newCtx := context.Background()
			pattern := fmt.Sprintf("%s*", constant.RedisPictureList)
			if err := p.pictureRepo.ClearCacheByPattern(newCtx, pattern); err != nil {
				p.log.Errorf("ClearCacheByPattern err:%v", err)
			}
			p.cache.Flush()
		}()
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
	picture.ReviewStatus = constant.Reviewing
	picture.ReviewMessage = "需要审核"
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

func (p *PictureUseCase) ListPageCache(ctx context.Context, req *PictureListCondition) (pictures []*model.Picture, total int32, err error) {
	if err := p.space.CheckAuthSpace(ctx, req.SpaceId, false); err != nil {
		return nil, 0, err
	}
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

	// 4. 异步更新多级缓存（忽略错误，目的就是即使数据库中没有数据也会更新缓存，这样可以避免缓存穿透）
	go func() {
		if picturesJson, err := json.Marshal(pictures); err == nil {
			p.cache.Set(redisKey, pictures, cache.DefaultExpiration)
			_ = p.pictureRepo.SetCache(ctx, redisKey, string(picturesJson))
		}
	}()

	// 5. 返回结果
	return pictures, total, err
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
	//使用事物
	if err = p.tx.Transaction(ctx, func(ctx context.Context) error {
		if err := p.pictureRepo.Delete(ctx, oldPicture.Pid); err != nil {
			return err
		}
		pattern := fmt.Sprintf("%s*", constant.RedisPictureList)
		if err := p.pictureRepo.ClearCacheByPattern(ctx, pattern); err != nil {
			return err
		}
		p.cache.Flush()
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

// EditPicture 这里是用户的上传逻辑，在这里不需要将照片更改为代审核的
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
	claims, err := authz.MustFromContext(ctx)
	if claims.RoleKey == constant.RoleUser {
		oldPicture.ReviewStatus = constant.Reviewing
	}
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
	fromContext, err := authz.MustFromContext(ctx)
	if err != nil {
		return err
	}
	picture.ReviewerID = fromContext.UserID
	picture.ReviewAt = time.Now()
	err = p.pictureRepo.UpdateReview(ctx, picture)
	go func() {
		newCtx := context.Background()
		pattern := fmt.Sprintf("%s*", constant.RedisPictureList)
		if err := p.pictureRepo.ClearCacheByPattern(newCtx, pattern); err != nil {
			p.log.Errorf("ClearCacheByPattern err:%v", err)
		}
		p.cache.Flush()
	}()
	return err
}

// BatchPicture 爬虫爬取图片
func (p *PictureUseCase) BatchPicture(ctx context.Context, req *v1.PictureUploadByBatchRequest) (int32, error) {
	var tags string
	if len(req.Tags) != 0 {
		bytes, err := json.Marshal(req.Tags)
		tags = string(bytes)
		if err != nil {
			return 0, constant.ErrParams
		}
	}
	var downloadImageDirectly = func(url string, count int) {
		pictureInfo, err := p.oss.UploadPictureAndParseByUrl(ctx, &PictureInfo{
			Url:     url,
			SpaceId: int64(0),
		})
		if err != nil {
			p.log.Errorf("上传图片失败: %v", err)
			return
		}
		_, err = p.SaveBatchPicture(ctx, &model.Picture{
			URL:          pictureInfo.Url,
			Webp:         pictureInfo.Webp,
			ThumbnailURL: pictureInfo.ThumbnailUrl,
			PicName:      fmt.Sprintf("%s%d", req.SearchText, count+1),
			PicSize:      pictureInfo.PicSize,
			PicWidth:     int32(pictureInfo.PicWidth),
			PicHeight:    int32(pictureInfo.PicHeight),
			PicScale:     float64(pictureInfo.PicScale),
			PicFormat:    pictureInfo.PicFormat,
			Category:     req.Category,
			Tags:         tags,
			Introduction: req.Introduction,
		})
	}
	// 初始化随机种子
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 随机选择subreddit版块
	subreddits := []string{"pics", "EarthPorn", "itookapicture", "photocritique", "photographs", "nocontextpics", "mildlyinteresting"}
	selectedSubreddit := subreddits[r.Intn(len(subreddits))]

	// 随机选择排序方式
	sortTypes := []string{"hot", "top", "new", "rising"}
	selectedSort := sortTypes[r.Intn(len(sortTypes))]

	// 随机选择时间范围（仅对top排序有效）
	timeRanges := []string{"", "?t=day", "?t=week", "?t=month", "?t=year"}
	timeRange := ""
	if selectedSort == "top" {
		timeRange = timeRanges[r.Intn(len(timeRanges))]
	}

	// 创建一个Colly实例
	c := colly.NewCollector(
		colly.AllowedDomains("www.reddit.com", "old.reddit.com", "i.redd.it", "i.imgur.com", "imgur.com"),
	)

	// 设置User-Agent
	c.UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	// 设置请求头
	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
		r.Headers.Set("Accept-Language", "en-US,en;q=0.5")
		r.Headers.Set("Accept-Encoding", "gzip, deflate")
		r.Headers.Set("Connection", "keep-alive")
		r.Headers.Set("Upgrade-Insecure-Requests", "1")
		fmt.Printf("请求开始：%s\n", r.URL)
	})

	// 创建一个计数器，用于限制图片数量
	count := 0

	// 创建一个map用于去重，避免下载重复图片
	processedLinks := make(map[string]bool)

	// 注册HTML回调函数，用于解析图片链接
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		// 获取链接地址
		link := e.Attr("href")

		// 检查是否已经处理过这个链接
		if processedLinks[link] {
			return
		}

		// 处理可能的图片链接（包括Reddit和imgur）
		isPotentialImage := strings.HasSuffix(link, ".png") ||
			strings.HasSuffix(link, ".jpg") ||
			strings.HasSuffix(link, ".jpeg") ||
			strings.Contains(link, "i.redd.it") ||
			strings.Contains(link, "i.imgur.com") ||
			strings.Contains(link, "imgur.com/")

		if !isPotentialImage {
			return
		}

		// 限制图片数量
		if count >= int(req.Count) {
			return
		}

		// 如果是imgur链接但不是直接图片，转换为直接图片链接
		if strings.Contains(link, "imgur.com/") && !strings.HasSuffix(link, ".png") && !strings.HasSuffix(link, ".jpg") && !strings.HasSuffix(link, ".jpeg") {
			// 提取imgur ID并转换为图片链接
			if strings.Contains(link, "/gallery/") || strings.Contains(link, "/a/") {
				return // 跳过画廊链接
			}
			// 简单的imgur单图处理，转换为jpg
			imgurID := strings.TrimPrefix(link, "https://imgur.com/")
			imgurID = strings.TrimPrefix(imgurID, "http://imgur.com/")
			if len(imgurID) > 0 && !strings.Contains(imgurID, "/") {
				link = "https://i.imgur.com/" + imgurID + ".jpg"
				fmt.Printf("转换imgur链接为图片: %s\n", link)
			}
		}

		// 对于i.redd.it链接，直接下载
		if strings.Contains(link, "i.redd.it") {
			// 标记链接为已处理
			processedLinks[link] = true
			downloadImageDirectly(link, count)
			count++
			return
		}

		// 标记链接为已处理并访问
		processedLinks[link] = true
		c.Visit(link)
	})

	// 注册图片回调函数，用于下载图片
	c.OnResponse(func(r *colly.Response) {
		// 获取图片URL
		url := r.Request.URL.String()

		// 检查Content-Type确保是真正的图片
		contentType := r.Headers.Get("Content-Type")
		if !strings.Contains(contentType, "image") {
			fmt.Printf("跳过非图片内容: %s (Content-Type: %s)\n", url, contentType)
			return
		}

		// 检查响应体是否有内容
		if len(r.Body) == 0 {
			fmt.Printf("图片响应体为空: %s\n", url)
			return
		}

		// 检查文件大小，过滤掉过小的文件（可能是错误页面）
		if len(r.Body) < 1000 {
			fmt.Printf("文件过小，跳过: %s (大小: %d bytes)\n", url, len(r.Body))
			return
		}

		pictureInfo, err := p.oss.UploadPictureAndParseByUrl(ctx, &PictureInfo{
			Url:     url,
			SpaceId: int64(0),
		})
		if err != nil {
			p.log.Errorf("上传图片失败: %v", err)
			return
		}
		_, err = p.SaveBatchPicture(ctx, &model.Picture{
			URL:          pictureInfo.Url,
			Webp:         pictureInfo.Webp,
			ThumbnailURL: pictureInfo.ThumbnailUrl,
			PicName:      fmt.Sprintf("%s%d", req.SearchText, count+1),
			PicSize:      pictureInfo.PicSize,
			PicWidth:     int32(pictureInfo.PicWidth),
			PicHeight:    int32(pictureInfo.PicHeight),
			PicScale:     float64(pictureInfo.PicScale),
			PicFormat:    pictureInfo.PicFormat,
			Category:     req.Category,
			Tags:         tags,
			Introduction: req.Introduction,
		})
		count++
	})

	c.OnError(func(r *colly.Response, err error) {
		fmt.Printf("请求失败：%s\n", r.Request.URL)
		fmt.Println(err)
	})

	c.OnScraped(func(r *colly.Response) {
		fmt.Println("爬取结束")
	})

	// 构建URL并开始爬取
	baseURL := fmt.Sprintf("https://old.reddit.com/r/%s/%s/%s", selectedSubreddit, selectedSort, timeRange)
	fmt.Printf("访问URL: %s\n", baseURL)
	fmt.Println("爬取开始")
	c.Visit(baseURL)
	return int32(count), nil
}

// ListPageCache 批量获取文件 缓存

// PictureSearchByPicture 以图搜图
func (p *PictureUseCase) PictureSearchByPicture(ctx context.Context, url string) ([]*ImageSearchResult, error) {
	return p.api.GetImageList(ctx, url)
}

// 通过颜色来搜图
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
