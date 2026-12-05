package service

import (
	"errors"
	"net/http"
)

// AppError 表示可预测的业务错误，便于 handler 统一映射为规范 JSON 响应。
type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(httpStatus int, code, message string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
	}
}

func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

var (
	ErrAuthNotMatched = NewAppError(http.StatusUnauthorized, "AUTH_NOT_MATCHED", "未匹配到该团队或手机号记录，请核对信息或联系管理员在后台添加")
	ErrUserDisabled   = NewAppError(http.StatusForbidden, "USER_DISABLED", "当前账号已被停用，请联系管理员")
	ErrUnauthorized   = NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "登录态无效或已过期，请重新登录")
	ErrForbidden      = NewAppError(http.StatusForbidden, "FORBIDDEN", "无权限执行该操作")
	ErrNotFound       = NewAppError(http.StatusNotFound, "NOT_FOUND", "目标记录不存在")
)
