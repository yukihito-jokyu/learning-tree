package usecase

import (
	"errors"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
)

// ErrRevisionConflict は、取った後に別の変更が保存されていたことを表す。画面とスマホには errorCodes の表のコードで返す。
var ErrRevisionConflict = errors.New("usecase: revision conflict")

// FolderError は、フォルダを作れなかったことを表す。Reason は OS の返した理由。
type FolderError struct {
	Reason string
}

func (e *FolderError) Error() string { return "usecase: folder failed: " + e.Reason }

// ErrorInfo は、境界に返すエラーの中身。Reason は FOLDER_FAILED のときだけ入る。
type ErrorInfo struct {
	Code   string
	Reason string
}

var errorCodes = []struct {
	err  error
	code string
}{
	{err: appsetting.ErrInvalidKey, code: "APP_SETTING_INVALID_KEY"},
	{err: appsetting.ErrInvalidValue, code: "APP_SETTING_INVALID_VALUE"},
	{err: project.ErrInvalidProjectID, code: "PROJECT_INVALID_PROJECT_ID"},
	{err: project.ErrInvalidName, code: "PROJECT_INVALID_NAME"},
	{err: project.ErrInvalidDescription, code: "PROJECT_INVALID_DESCRIPTION"},
	{err: project.ErrNotFound, code: "PROJECT_NOT_FOUND"},
	{err: ErrRevisionConflict, code: "REVISION_CONFLICT"},
}

// DescribeError は、エラーを境界のコードに変える。表にないエラーは fallback にし、known に false を返す。
func DescribeError(err error, fallback string) (ErrorInfo, bool) {
	if folder, ok := errors.AsType[*FolderError](err); ok {
		return ErrorInfo{Code: "FOLDER_FAILED", Reason: folder.Reason}, true
	}

	for _, m := range errorCodes {
		if errors.Is(err, m.err) {
			return ErrorInfo{Code: m.code}, true
		}
	}

	return ErrorInfo{Code: fallback}, false
}
