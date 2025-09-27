package log

import (
	"go-ms-template/pkg/logger"
	"log/slog"
	"os"
)

var L *slog.Logger = nil

func logLvl(debug bool) slog.Level {
	if debug {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

func Load(debug bool) *slog.Logger {
	if L != nil {
		return L
	}

	handler := logger.NewHandler(os.Stdout, logLvl(debug))
	L = slog.New(handler)
	slog.SetDefault(L)

	return L
}
