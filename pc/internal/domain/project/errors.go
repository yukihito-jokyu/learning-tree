package project

import "errors"

// プロジェクトの集約のエラー。
var (
	ErrInvalidProjectID   = errors.New("project: invalid project id")
	ErrInvalidName        = errors.New("project: invalid name")
	ErrInvalidDescription = errors.New("project: invalid description")
	// ErrInvalidDefaultRootTemplateID は、元の動画用の既定に root 種類の保存済みのテンプレートでないものを選んだことを表す
	ErrInvalidDefaultRootTemplateID = errors.New("project: invalid default root template id")
	// ErrInvalidDefaultDeriveTemplateID は、派生用の既定に derive 種類の保存済みのテンプレートでないものを選んだことを表す
	ErrInvalidDefaultDeriveTemplateID = errors.New("project: invalid default derive template id")
	// ErrInvalidVoice は、声の参照の形が違うか、録音から作った声や VOICEVOX の話者が無いことを表す
	ErrInvalidVoice = errors.New("project: invalid voice")
	ErrNotFound     = errors.New("project: not found")
	// ErrInvalidTransition は、もう削除中のプロジェクトを削除中にしようとしたことを表す（STATE_CONFLICT）
	ErrInvalidTransition = errors.New("project: invalid transition")
)
