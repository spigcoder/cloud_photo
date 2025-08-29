package ai

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/pkg/common/constant"
	"encoding/json"
	errors2 "errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/go-kratos/kratos/v2/log"
)

type aliAiRepo struct {
	log  *log.Helper
	conf *conf.Ai
}

// NewAliAiRepo .
func NewAliAiRepo(c *conf.Ai, logger log.Logger) biz.AiRepo {
	return &aliAiRepo{
		conf: c,
		log:  log.NewHelper(log.With(logger, "module", "app/admin/internal/pkg/oss")),
	}
}

func (a *aliAiRepo) CreateOutPaintingTask(ctx context.Context, condition *v1.ImageOutPainting) (string, error) {
	condition.Model = "image-out-painting" //固定条件
	marshal, _ := json.Marshal(condition)
	// 创建请求
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	req, err := http.NewRequest(http.MethodPost, constant.CREATE_OUT_PAINITING_TASK_URL, strings.NewReader(string(marshal)))
	if err != nil {
		a.log.Error(err)
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-Async", "enable")
	req.Header.Set("Authorization", "Bearer "+a.conf.AliKey)
	resp, err := client.Do(req)
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
		}
	}(resp.Body)
	// 检查请求状态
	if resp.StatusCode != http.StatusOK {
		return "", constant.ErrApi
	}
	//解析响应结果
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result v1.ImageSuccessTaskResponse
	if err := protojson.Unmarshal(body, &result); err != nil {
		return "", err
	}
	return result.Output.TaskId, nil
}

func (a *aliAiRepo) GetImageOutPaintingTask(ctx context.Context, id string) (*v1.ImageOutPaintingSuccessTaskResponse, error) {
	// 创建请求
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	req, err := http.NewRequest(http.MethodGet, strings.ReplaceAll(constant.GET_OUT_PAINITING_TASK_URL, "%s", id), nil)
	if err != nil {
		a.log.Error(err)
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.conf.AliKey)
	resp, err := client.Do(req)
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
		}
	}(resp.Body)
	// 检查请求状态
	if resp.StatusCode != http.StatusOK {
		return nil, constant.ErrApi
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}                     // 未知类型的响应 保存到RawMessage中
	if err := json.Unmarshal(body, &result); err != nil { // 如果是 JSON 则用 json.Unmarshal
		return nil, err
	}
	put := result["output"].(map[string]interface{})
	switch put["task_status"].(string) {
	case "SUCCEEDED":
		// 返回成功逻辑
		var response v1.ImageOutPaintingSuccessTaskResponse
		if err := protojson.Unmarshal(body, &response); err != nil {
			return nil, err
		}
		return &response, nil
	case "FAILED":
		// 返回错误逻辑
		return nil, errors2.New(put["message"].(string))
	case "RUNNING", "PENDING":
		// 返回进行中逻辑（例如轮询或等待）
		fmt.Println(put["task_status"].(string))
		return nil, nil
	default:
		return nil, constant.ErrApi
	}
}
