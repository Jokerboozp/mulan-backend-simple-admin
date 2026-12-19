package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

var (
	ErrBadRequest = errors.New("bad request")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

// Operator 从 Simple Admin JWT Context 中解析的操作人信息 / Authenticated operator extracted from JWT context.
type Operator struct {
	UserID   int64
	TenantID int64
	DeptID   int64
}

// PageQuery 通用分页与关键词查询参数 / Common pagination and search query.
type PageQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int16
}

// Offset 计算 SQL OFFSET 偏移量 / Compute SQL OFFSET value.
func (q PageQuery) Offset() int {
	if q.Page <= 1 {
		return 0
	}
	return (q.Page - 1) * q.PageSize
}

// PageResult 通用分页响应结构 / Common paged list response.
type PageResult[T any] struct {
	Total int64 `json:"total"`
	Data  []T   `json:"data"`
	Page  int   `json:"page"`
	Size  int   `json:"pageSize"`
}

// BaseResp 对齐 Simple Admin 统一 JSON 响应格式 / Standard response envelope aligned with Simple Admin UI.
type BaseResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// ExtractOperator 从 go-zero JWT 上下文提取操作人标识（兼容数值与字符串声明）/
// Extract operator claims from go-zero JWT context.
func ExtractOperator(ctx context.Context) Operator {
	return Operator{
		UserID:   parseCtxInt64(ctx, "userId"),
		TenantID: parseCtxInt64(ctx, "tenantId"),
		DeptID:   parseCtxInt64(ctx, "deptId"),
	}
}

func parseCtxInt64(ctx context.Context, key string) int64 {
	if ctx == nil {
		return 0
	}
	v := ctx.Value(key)
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	case json.Number:
		n, _ := val.Int64()
		return n
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		return n
	default:
		return 0
	}
}

// ParsePageQuery 解析分页参数（支持 page/pageSize，默认 1/20，上限 200）/ Parse pagination query parameters.
func ParsePageQuery(r *http.Request) PageQuery {
	q := r.URL.Query()
	page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(strings.TrimSpace(q.Get("pageSize")))
	if pageSize < 1 {
		pageSize = 20
	} else if pageSize > 200 {
		pageSize = 200
	}
	var status *int16
	if raw := strings.TrimSpace(q.Get("status")); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 16); err == nil {
			s := int16(v)
			status = &s
		}
	}
	return PageQuery{
		Page:     page,
		PageSize: pageSize,
		Keyword:  strings.TrimSpace(q.Get("keyword")),
		Status:   status,
	}
}

// ParseIDParam 解析路径参数中的正整数 ID / Parse positive int64 path variable.
func ParseIDParam(r *http.Request, name string) (int64, error) {
	vars := pathvar.Vars(r)
	raw := strings.TrimSpace(vars[name])
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: invalid %s", ErrBadRequest, name)
	}
	return id, nil
}

// DecodeJSON 反序列化 JSON 请求体 / Decode JSON request body.
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return fmt.Errorf("%w: empty request body", ErrBadRequest)
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", ErrBadRequest, err)
	}
	return nil
}

// WriteOK 写入成功响应 / Write standard success JSON response.
func WriteOK(w http.ResponseWriter, data any) {
	httpx.WriteJson(w, http.StatusOK, BaseResp{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

// WriteError 按错误类型映射 HTTP 状态码与业务码 / Map sentinel errors to HTTP responses.
func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := 500
	switch {
	case errors.Is(err, ErrBadRequest):
		status = http.StatusBadRequest
		code = 400
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
		code = 404
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
		code = 409
	}
	httpx.WriteJson(w, status, BaseResp{
		Code: code,
		Msg:  err.Error(),
	})
}
