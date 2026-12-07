// Package requestlog は、依頼ごとのログの1行（表 request_logs の1行）を表す。
package requestlog

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/request"
)

// maxMessageLength は1行の文字数の上限。長い出力は切り詰め、ログの表が膨らまないようにする。
const maxMessageLength = 2000

// Level はログの重さ。値は設計書の request_logs.level と同じ文字列。
type Level string

// ログの重さ。
const (
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

// RequestLog は、依頼のログの1行。順番（seq）は保存するときに記録が決める。
type RequestLog struct {
	requestID request.ID
	seq       int64
	at        time.Time
	level     Level
	message   string
}

// Record は、保存した1行の値。Reconstruct に渡す。
type Record struct {
	RequestID request.ID
	Seq       int64
	At        time.Time
	Level     Level
	Message   string
}

// New は、依頼のログの1行を作る。改行はスペースに変えて1行にし、前後の空白を除いて 2000 文字までに切り詰める。
// 重さが決まった値でなければ ErrInvalidLevel、中身が空なら ErrInvalidMessage を返す。
func New(requestID request.ID, level Level, message string, now time.Time) (*RequestLog, error) {
	if level != LevelInfo && level != LevelWarn && level != LevelError {
		return nil, ErrInvalidLevel
	}

	message = strings.TrimSpace(strings.Join(strings.Fields(message), " "))
	if message == "" {
		return nil, ErrInvalidMessage
	}

	if utf8.RuneCountInString(message) > maxMessageLength {
		message = string([]rune(message)[:maxMessageLength])
	}

	return &RequestLog{requestID: requestID, at: now, level: level, message: message}, nil
}

// Reconstruct は保存したものからの復元専用。検証済みのデータであることを前提とする。
func Reconstruct(r Record) *RequestLog {
	return &RequestLog{requestID: r.RequestID, seq: r.Seq, at: r.At, level: r.Level, message: r.Message}
}

// RequestID は依頼の ID を返す。
func (l *RequestLog) RequestID() request.ID { return l.requestID }

// Seq は依頼の中の順番を返す。1 から始まる。保存する前は 0。
func (l *RequestLog) Seq() int64 { return l.seq }

// At は書いた時刻を返す。
func (l *RequestLog) At() time.Time { return l.at }

// Level は重さを返す。
func (l *RequestLog) Level() Level { return l.level }

// Message は1行の中身を返す。
func (l *RequestLog) Message() string { return l.message }
