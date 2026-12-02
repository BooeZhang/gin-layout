package httpserver

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/contract/apperr"
	"gin-layout/internal/contract/transport"
)

type errorDescriptor struct {
	HTTPStatus int
	Code       int
	Message    string
}

func decodeError(err error) errorDescriptor {
	if err == nil {
		return errorDescriptor{HTTPStatus: http.StatusOK, Code: 0, Message: "ok"}
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) && appErr != nil {
		return errorDescriptor{HTTPStatus: appErr.Status(), Code: appErr.Code(), Message: appErr.Message()}
	}
	return errorDescriptor{
		HTTPStatus: http.StatusInternalServerError,
		Code:       apperr.ErrInternal.Code(),
		Message:    apperr.ErrInternal.Message(),
	}
}

func writeError(c *gin.Context, err error) {
	d := decodeError(err)
	c.JSON(d.HTTPStatus, transport.Response{Code: d.Code, Message: d.Message})
}
