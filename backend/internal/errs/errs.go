package errs

import "net/http"

// AppError 业务错误,携带错误码与 HTTP 状态
type AppError struct {
	Code    int
	Status  int
	Message string
}

func (e *AppError) Error() string { return e.Message }

// New 构造业务错误
func New(code, status int, message string) *AppError {
	return &AppError{Code: code, Status: status, Message: message}
}

// 常用业务错误(供 service / api 共用,避免循环引用)
var (
	ErrInternal         = New(1000, http.StatusInternalServerError, "服务器内部错误")
	ErrUnauthorized     = New(1001, http.StatusUnauthorized, "未登录或登录已过期")
	ErrForbidden        = New(1002, http.StatusForbidden, "没有权限执行此操作")
	ErrNotFound         = New(1004, http.StatusNotFound, "资源不存在")
	ErrBadRequest       = New(1005, http.StatusBadRequest, "请求参数错误")
	ErrUsernameExists   = New(1101, http.StatusBadRequest, "用户名已存在")
	ErrProjectKeyExists = New(1102, http.StatusBadRequest, "项目 KEY 已存在")
)
