package pkg

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

// 全局变量
var output string // 输出文件夹，动态生成
var limit = 20

func Crawler() {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 随机选择subreddit版块
	subreddits := []string{"pics", "EarthPorn", "itookapicture", "photocritique", "photographs", "nocontextpics", "mildlyinteresting"}
	selectedSubreddit := subreddits[rand.Intn(len(subreddits))]

	// 随机选择排序方式
	sortTypes := []string{"hot", "top", "new", "rising"}
	selectedSort := sortTypes[rand.Intn(len(sortTypes))]

	// 随机选择时间范围（仅对top排序有效）
	timeRanges := []string{"", "?t=day", "?t=week", "?t=month", "?t=year"}
	timeRange := ""
	if selectedSort == "top" {
		timeRange = timeRanges[rand.Intn(len(timeRanges))]
	}

	// 动态生成输出目录名称
	output = fmt.Sprintf("reddit_%s_%s_images", selectedSubreddit, selectedSort)

	fmt.Printf("本次爬取版块: r/%s, 模式: %s%s\n", selectedSubreddit, selectedSort, timeRange)
	fmt.Printf("输出目录: %s\n", output)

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
		if count >= limit {
			return
		}

		fmt.Printf("找到图片链接: %s\n", link)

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

		// 生成清洁的文件名
		var filename string

		// 处理Reddit重定向的media URL
		if strings.Contains(url, "reddit.com/media") && strings.Contains(url, "i.redd.it") {
			// 从URL参数中提取原始图片URL
			if strings.Contains(url, "url=") {
				// 解码URL参数
				parts := strings.Split(url, "url=")
				if len(parts) > 1 {
					// 获取编码的URL部分
					encodedURL := strings.Split(parts[1], "&")[0]
					// 简单解码%2F为/，%3A为:
					decodedURL := strings.ReplaceAll(encodedURL, "%3A", ":")
					decodedURL = strings.ReplaceAll(decodedURL, "%2F", "/")
					// 从解码的URL中提取文件名
					filename = filepath.Base(decodedURL)
				}
			}
		} else if strings.Contains(url, "i.redd.it") {
			// 直接的i.redd.it链接
			filename = filepath.Base(url)
		}

		// 确保文件名有效，并强制使用PNG扩展名
		if filename == "" || filename == "/" || !strings.Contains(filename, ".") {
			filename = fmt.Sprintf("reddit_pics_%d.png", count+1)
		} else if !strings.HasSuffix(filename, ".png") {
			// 如果不是PNG扩展名，强制改为PNG
			base := strings.TrimSuffix(filename, filepath.Ext(filename))
			filename = base + ".png"
		}

		// 创建输出文件夹（如果不存在）
		if _, err := os.Stat(output); os.IsNotExist(err) {
			os.Mkdir(output, 0755)
		}

		// 创建图片文件
		file, err := os.Create(filepath.Join(output, filename))
		if err != nil {
			log.Printf("创建文件失败: %v", err)
			return
		}
		defer file.Close()

		// 写入图片数据
		_, err = file.Write(r.Body)
		if err != nil {
			log.Printf("写入文件失败: %v", err)
			return
		}

		fmt.Printf("成功下载图片：%s (大小: %d bytes, Content-Type: %s)\n", filename, len(r.Body), contentType)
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
}

// 直接下载图片函数
func downloadImageDirectly(url string, index int) {
	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}

	// 设置请求头模拟浏览器
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/webp,image/apng,image/*,*/*;q=0.8")
	req.Header.Set("Referer", "https://rabbit.com") // 根据实际网站调整

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("下载图片失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("HTTP状态错误: %d\n", resp.StatusCode)
		return
	}

	// 获取文件扩展名
	ext := filepath.Ext(url)
	if ext == "" {
		ext = ".jpg" // 默认扩展名
	}

	// 生成文件名
	filename := fmt.Sprintf("rabbit_image_%d%s", index, ext)
	filePath := filepath.Join(output, filename)

	// 创建输出目录（如果不存在）
	if _, err := os.Stat(output); os.IsNotExist(err) {
		os.Mkdir(output, 0755)
	}

	// 创建文件
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	defer file.Close()

	// 复制数据
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		fmt.Printf("保存文件失败: %v\n", err)
		return
	}

	fmt.Printf("成功下载: %s\n", filename)
}

// 使用示例和说明：
// 1. 运行前请先安装依赖: go mod tidy
// 2. 需要根据实际的rabbit网站调整以下内容：
//    - targetURL: 实际的图片页面URL
//    - HTML选择器: 根据网站结构调整img标签选择器
//    - 域名限制: 调整DomainGlob中的域名
//    - Referer: 调整为实际网站域名
// 3. 运行命令: go run rabbit_crawler.go
// 4. 图片将保存到 ./rabbit_images 目录中
