package data

import (
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"

	"github.com/go-kratos/kratos/v2/log"
)

// 目的是实现以图搜图，首先通过URL调用百度接口
// 获得对应的图片列表，然后将其数据进行显示
type apiRepo struct {
	data *Data
	log  *log.Helper
}

// NewApiRepo .
func NewApiRepo(data *Data, logger log.Logger) biz.ApiRepo {
	return &apiRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// GetImagePageUrl 获取图片搜索结果页面
func (a *apiRepo) GetImagePageUrl(imageUrl string) (string, error) {
	// 准备请求参数
	formData := url.Values{}
	formData.Set("image", imageUrl)
	formData.Set("tn", "pc")
	formData.Set("from", "pc")
	formData.Set("image_source", "PC_UPLOAD_URL")

	// 获取当前时间戳 毫秒级
	timestamp := time.UnixMilli(time.Now().Unix()).UnixMilli()

	// 请求地址
	apiUrl := fmt.Sprintf("https://graph.baidu.com/upload?uptime=%d", timestamp)

	// 发送 POST请求到百度接口
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	req, err := http.NewRequest(http.MethodPost, apiUrl, strings.NewReader(formData.Encode()))
	if err != nil {
		a.log.Error("POST请求失败:", err)
		return "", err
	}
	// 添加请求头 acs-token 必须添加
	req.Header.Set("acs-token", strconv.Itoa(rand.Int()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		a.log.Error("POST请求失败:", err)
		return "", err
	}
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
		}
	}(resp.Body)

	// 检查请求状态
	if resp.StatusCode != http.StatusOK {
		return "", constant.ErrApi
	}

	//解析响应结果
	// 1. 获取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result map[string]interface{}
	// 2. 序列化JSON数据
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	if result == nil {
		return "", constant.ErrNotFound
	}
	// 3. 检查状态码
	status, ok := result["status"].(float64)
	if !ok || int(status) != 0 {
		return "", constant.ErrApi
	}
	// 4. 获取data数据
	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return "", errors.New("invalid response format: missing data field")
	}
	// 5. 获取url
	rawUrl, ok := data["url"].(string)
	if !ok {
		return "", errors.New("invalid response format: missing url field")
	}

	// 6. 对url进行解码
	searchResultUrl, err := url.QueryUnescape(rawUrl)
	if err != nil || searchResultUrl == "" {
		return "", constant.ErrNotFoundEffect
	}
	return searchResultUrl, nil
}

// GetImageFirstUrl 获取图片列表页面地址
func (a *apiRepo) GetImageFirstUrl(url string) (firstUrl string, err error) {
	c := colly.NewCollector()

	// 从 script 标签中获取数据
	c.OnHTML("script", func(e *colly.HTMLElement) {
		scriptContent := e.Text // 获取正文内容
		if strings.Contains(scriptContent, "\"firstUrl\"") {
			// 使用正则表达式提取 firstUrl
			// \s* 多次匹配任何空白符号
			// (.*?) 非贪婪匹配 匹配双引号内的任意内容
			pattern := regexp.MustCompile(`"firstUrl"\s*:\s*"(.*?)"`) //创建表达式
			matches := pattern.FindStringSubmatch(scriptContent)      // 使用表达式去匹配内容
			// 检查是否内容长度有效
			if len(matches) > 1 {
				firstUrl = matches[1]
				// 处理转义字符
				firstUrl = strings.ReplaceAll(firstUrl, "\\/", "/")
			}
		}
	})

	//错误处理
	c.OnError(func(r *colly.Response, e error) {
		err = constant.ErrNotFoundEffect
	})

	// 获取数据
	err = c.Visit(url)
	return
}

// GetImageList 获取图片列表
func (a *apiRepo) GetImageList(url string) ([]*biz.ImageSearchResult, error) {
	// 发起get请求
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(resp.Body)
	// 检查请求状态
	if resp.StatusCode != http.StatusOK {
		return nil, constant.ErrNotFoundEffect
	}
	// 读取响应结果
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, constant.ErrNotFoundEffect
	}
	return a.processResponse(body)
}

func (a *apiRepo) processResponse(body []byte) ([]*biz.ImageSearchResult, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, constant.ErrNotFoundEffect
	}
	// 检验data数据
	// 1. 检查data字段是否存在
	data, ok := result["data"]
	if !ok {
		return nil, constant.ErrNotFoundEffect
	}
	// 2. 检查data是否为map
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil, constant.ErrNotFoundEffect
	}
	// 3. 检查list字段是否存在
	list, ok := dataMap["list"]
	if !ok {
		return nil, constant.ErrNotFoundEffect
	}
	// 将list转化为结构体字段
	var imageList []*biz.ImageSearchResult
	marshal, err := json.Marshal(list)
	if err != nil {
		return nil, constant.ErrNotFoundEffect
	}
	if err := json.Unmarshal(marshal, &imageList); err != nil {
		return nil, constant.ErrNotFoundEffect
	}
	return imageList, nil
}
