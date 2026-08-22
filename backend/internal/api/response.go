package api

import (
	"errors"
	"net/http"

	"bugmanager/internal/errs"

	"github.com/gin-gonic/gin"
)

// AppError 业务错误,携带错误码与 HTTP 状态(兼容旧引用)
type AppError = errs.AppError

// NewError 构造业务错误
func NewError(code, status int, message string) *errs.AppError {
	return errs.New(code, status, message)
}

// 常用业务错误(直接复用 errs 包定义,保证类型一致)
var (
	ErrUnauthorized     = errs.ErrUnauthorized
	ErrForbidden        = errs.ErrForbidden
	ErrNotFound         = errs.ErrNotFound
	ErrBadRequest       = errs.ErrBadRequest
	ErrInternal         = errs.ErrInternal
	ErrUsernameExists   = errs.ErrUsernameExists
	ErrProjectKeyExists = errs.ErrProjectKeyExists
)

// Response 统一返回结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// PageData 分页数据
type PageData struct {
	Items    interface{} `json:"items"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: data})
}

func OKPage(c *gin.Context, items interface{}, total int64, page, pageSize int) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: PageData{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	}})
}

func Fail(c *gin.Context, err error) {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, Response{Code: appErr.Code, Message: appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, Response{Code: 1000, Message: "服务器内部错误"})
}
