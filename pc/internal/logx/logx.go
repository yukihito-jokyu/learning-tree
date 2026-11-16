// Package logx はアプリのログ（logs/app.log、10MiB で入れ替え、5 つまで残す。T025）を作る。
package logx

import (
	"io"
	"log/slog"

	"gopkg.in/natefinch/lumberjack.v2"
)

// New は JSON の 1 行ずつのログを返す。閉じるときは返した Closer を閉じる。
func New(path string, level slog.Level) (*slog.Logger, io.Closer) {
	w := &lumberjack.Logger{Filename: path, MaxSize: 10, MaxBackups: 4}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})), w
}
