package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/pkg/common/constant"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/go-kratos/kratos/v2/log"
)

// 我们接口中post请求最多 put最少
var methods = []string{
	http.MethodPost,
	http.MethodGet,
	http.MethodDelete,
	http.MethodPut,
}

type ApisListCondition struct {
	Group string
	Page  int32
	Size  int32
}

type ApisRepo interface {
	SaveApis(ctx context.Context, apis []*model.SysAPI) error
	Count(ctx context.Context, condition *ApisListCondition) (int32, error)
	ListPage(ctx context.Context, condition *ApisListCondition) ([]*model.SysAPI, error)
	ApisFindAll(ctx context.Context) ([]*model.SysAPI, error)
	ListGroup(ctx context.Context) ([]*model.SysAPI, error)
	SelectApis(ctx context.Context, ids []int64) ([]*model.SysAPI, error)
}

type ApisUseCase struct {
	repo   ApisRepo
	log    *log.Helper
	tx     Transaction
	casbin *CasbinRuleUseCase
}

func NewApisUseCase(repo ApisRepo, logger log.Logger, tx Transaction, casbin *CasbinRuleUseCase) *ApisUseCase {
	return &ApisUseCase{
		log:    log.NewHelper(logger),
		repo:   repo,
		tx:     tx,
		casbin: casbin,
	}
}

// RefreshApis 刷新数据口中全部接口 其中Apis服务的接口我们要手动注册
func (a *ApisUseCase) RefreshApis(ctx context.Context) error {
	sysApis := make([]*model.SysAPI, 0, 100) // 定的大一点 避免扩容
	// 创建扫描对象
	loader := openapi3.NewLoader()
	// 通过文件路径扫描
	doc, err := loader.LoadFromFile("api/go_web/v1/openapi.yaml")
	if err != nil {
		a.log.Error(err)
		return constant.ErrUrlNotFound
	}
	// 验证文件是否合法
	err = doc.Validate(ctx)
	if err != nil {
		return constant.ErrNotEffect
	}
	now := time.Now()
	// 遍历所有接口路径
	for _, path := range doc.Paths.InMatchingOrder() {
		// 通过路径获取接口内容
		operations := doc.Paths.Value(path).Operations()
		for _, method := range methods {
			operation, ok := operations[method]
			if !ok {
				continue
			}
			split := strings.Split(operation.OperationID, "_")
			// 公共前置
			pathCommon := "/api.go_web.v1."
			sysApis = append(sysApis, &model.SysAPI{
				ID:          0,
				APIGroup:    split[0],
				Path:        fmt.Sprintf("%s%s/%s", pathCommon, split[0], split[1]),
				Description: operation.Description,
				UpdatedAt:   now,
				CreatedAt:   now,
				Method:      method,
			})
		}
	}
	// 保存接口 如有接口发生更新 我们同步到casbin_rule中
	err = a.tx.Transaction(ctx, func(ctx context.Context) error {
		apisOldAll := make(map[string]*model.SysAPI) // 所有的旧接口
		ApisAll, err := a.repo.ApisFindAll(ctx)
		if err != nil {
			return err
		}
		for _, v := range ApisAll {
			// 利用path和method达到唯一性
			apisOldAll[v.Path+v.Method] = v
		}
		// 删除旧接口与新接口不一致的内容
		for _, v := range sysApis {
			// 删除新旧接口一致的内容
			if _, ok := apisOldAll[v.Path+v.Method]; ok {
				delete(apisOldAll, v.Path+v.Method)
			}
		}
		for _, v := range apisOldAll {
			if err := a.casbin.CasbinRuleDelete(ctx, v.Path, v.Method); err != nil {
				return err
			}
		}
		// 保存新的全部的接口内容
		if err := a.repo.SaveApis(ctx, sysApis); err != nil {
			return err
		}
		return nil
	})
	return err
}

func (a *ApisUseCase) ListPage(ctx context.Context, req *v1.ListApisRequest) ([]*model.SysAPI, int32, error) {
	condition := &ApisListCondition{
		Group: req.ApiGroup,
		Page:  req.Page,
		Size:  req.Size,
	}
	count, err := a.repo.Count(ctx, condition)
	if err != nil {
		return nil, 0, err
	}
	page, err := a.repo.ListPage(ctx, condition)
	if err != nil {
		return nil, 0, err
	}
	return page, count, nil
}
func (a *ApisUseCase) ListGroup(ctx context.Context) ([]string, error) {
	page, err := a.repo.ListGroup(ctx)
	if err != nil {
		return nil, err
	}
	group := make([]string, 0, 10)
	for _, v := range page {
		group = append(group, v.APIGroup)
	}
	return group, nil
}
func (a *ApisUseCase) SelectApisById(ctx context.Context, ids []int64) ([]*model.SysAPI, error) {
	return a.repo.SelectApis(ctx, ids)
}
