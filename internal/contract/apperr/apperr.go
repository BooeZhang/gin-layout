// Package apperr 定义与传输层解耦的业务错误。
//
// 五位错误码的前三位就是 HTTP 状态码：40401 -> 404。
// 后两位区分同一状态内的不同客户端动作，序号永不回收。
package apperr

type Error struct {
	code    int
	message string
}

func New(code int, message string) *Error {
	return &Error{code: code, message: message}
}

func (e *Error) Error() string   { return e.message }
func (e *Error) Code() int       { return e.code }
func (e *Error) Status() int     { return e.code / 100 }
func (e *Error) Message() string { return e.message }

var (
	ErrMalformedBody  = New(40001, "请求体格式不正确")
	ErrMalformedQuery = New(40002, "查询参数格式不正确")
	ErrInternal       = New(50001, "internal server error")
)
