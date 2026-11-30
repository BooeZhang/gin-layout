package web

import (
	"errors"
	"net/http"

	"gin-layout/internal/shared/apperror"
)

// ErrorDescriptor 是应用错误到 HTTP 响应的唯一映射结果。
type ErrorDescriptor struct {
	HTTPStatus int
	Code       int
	Message    string
}

// DecodeError 将应用错误转换为统一的 Web 响应描述。
// 状态码由错误码前三位推导，因此这里不存在"状态与码"的第二份映射表。
func DecodeError(err error) ErrorDescriptor {
	if err == nil {
		return ErrorDescriptor{HTTPStatus: http.StatusOK, Code: 0, Message: "ok"}
	}

	var appErr *apperror.Error
	if errors.As(err, &appErr) && appErr != nil {
		return ErrorDescriptor{
			HTTPStatus: appErr.Status(),
			Code:       appErr.Code(),
			Message:    appErr.Message(),
		}
	}

	// 非业务错误（数据库、网络等）：细节只进日志，响应保持不透明。
	return ErrorDescriptor{
		HTTPStatus: http.StatusInternalServerError,
		Code:       apperror.ErrInternal.Code(),
		Message:    apperror.ErrInternal.Message(),
	}
}
