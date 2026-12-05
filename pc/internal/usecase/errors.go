package usecase

import (
	"errors"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
)

// ErrorInfo は、境界に返すエラーの中身。
type ErrorInfo struct {
	Code string
}

var errorCodes = []struct {
	err  error
	code string
}{
	{err: appsetting.ErrInvalidKey, code: "APP_SETTING_INVALID_KEY"},
	{err: appsetting.ErrInvalidValue, code: "APP_SETTING_INVALID_VALUE"},
}

// DescribeError は、エラーを境界のコードに変える。表にないエラーは fallback にし、known に false を返す。
func DescribeError(err error, fallback string) (ErrorInfo, bool) {
	for _, m := range errorCodes {
		if errors.Is(err, m.err) {
			return ErrorInfo{Code: m.code}, true
		}
	}

	return ErrorInfo{Code: fallback}, false
}
