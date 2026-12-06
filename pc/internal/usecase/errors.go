package usecase

import (
	"errors"
	"strings"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/appsetting"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/project"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
)

// ErrRevisionConflict は、取った後に別の変更が保存されていたことを表す。画面とスマホには errorCodes の表のコードで返す。
var ErrRevisionConflict = errors.New("usecase: revision conflict")

// FolderError は、フォルダを作れなかったことを表す。Reason は OS の返した理由。
type FolderError struct {
	Reason string
}

func (e *FolderError) Error() string { return "usecase: folder failed: " + e.Reason }

// StateConflictError は、今の状態では操作できないことを表す。
type StateConflictError struct {
	CurrentState string
}

func (e *StateConflictError) Error() string { return "usecase: state conflict: " + e.CurrentState }

// TemplateIsDefaultError は、テンプレートがどれかのプロジェクトの既定なので削除できないことを表す
// （設計書の「テンプレートを削除する」の is_default）。ProjectNames は既定にしているプロジェクトの名前の一覧。
type TemplateIsDefaultError struct {
	ProjectNames []string
}

func (e *TemplateIsDefaultError) Error() string {
	return "usecase: template is default: " + strings.Join(e.ProjectNames, ", ")
}

// ErrorInfo は、境界に返すエラーの中身。Reason は FOLDER_FAILED、CurrentState は STATE_CONFLICT、
// Names は MISSING_PLACEHOLDER と UNKNOWN_PLACEHOLDER、ProjectNames は TEMPLATE_IS_DEFAULT のときだけ入る。
type ErrorInfo struct {
	Code         string
	Reason       string
	CurrentState *string
	Names        []string
	ProjectNames []string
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
	{err: project.ErrInvalidDefaultRootTemplateID, code: "PROJECT_INVALID_DEFAULT_ROOT_TEMPLATE_ID"},
	{err: project.ErrInvalidDefaultDeriveTemplateID, code: "PROJECT_INVALID_DEFAULT_DERIVE_TEMPLATE_ID"},
	{err: project.ErrNotFound, code: "PROJECT_NOT_FOUND"},
	{err: template.ErrInvalidTemplateID, code: "TEMPLATE_INVALID_TEMPLATE_ID"},
	{err: template.ErrInvalidKind, code: "TEMPLATE_INVALID_KIND"},
	{err: template.ErrInvalidName, code: "TEMPLATE_INVALID_NAME"},
	{err: template.ErrInvalidDescription, code: "TEMPLATE_INVALID_DESCRIPTION"},
	{err: template.ErrInvalidLengthLabel, code: "TEMPLATE_INVALID_LENGTH_LABEL"},
	{err: template.ErrInvalidBody, code: "TEMPLATE_INVALID_BODY"},
	{err: template.ErrNotFound, code: "TEMPLATE_NOT_FOUND"},
	{err: template.ErrMissingPlaceholder, code: "MISSING_PLACEHOLDER"},
	{err: template.ErrUnknownPlaceholder, code: "UNKNOWN_PLACEHOLDER"},
	{err: ErrRevisionConflict, code: "REVISION_CONFLICT"},
}

// DescribeError は、エラーを境界のコードに変える。表にないエラーは fallback にし、known に false を返す。
func DescribeError(err error, fallback string) (ErrorInfo, bool) {
	if conflict, ok := errors.AsType[*StateConflictError](err); ok {
		state := conflict.CurrentState

		return ErrorInfo{Code: "STATE_CONFLICT", CurrentState: &state}, true
	}

	if folder, ok := errors.AsType[*FolderError](err); ok {
		return ErrorInfo{Code: "FOLDER_FAILED", Reason: folder.Reason}, true
	}

	if isDefault, ok := errors.AsType[*TemplateIsDefaultError](err); ok {
		return ErrorInfo{Code: "TEMPLATE_IS_DEFAULT", ProjectNames: isDefault.ProjectNames}, true
	}

	var names []string
	if placeholder, ok := errors.AsType[*template.PlaceholderError](err); ok {
		names = placeholder.Names
	}

	for _, m := range errorCodes {
		if errors.Is(err, m.err) {
			return ErrorInfo{Code: m.code, Names: names}, true
		}
	}

	return ErrorInfo{Code: fallback}, false
}
