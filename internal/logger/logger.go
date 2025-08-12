package logger

import (
	"os"

	"github.com/Galdoba/ffscan/internal/config"
	"github.com/Galdoba/golog"
)

func New(cfg *config.Config) *golog.Logger {
	logger := golog.New()
	if !cfg.Logger.Enabled {
		return logger
	}
	handlers := []*golog.MessageHandler{}
	level := golog.StringToLevel(cfg.Logger.Level)
	if cfg.Logger.WriteTerminal {
		consoleHandler := golog.NewHandler(os.Stderr, level, golog.NewTextFormatter(
			golog.WithColor(cfg.Logger.UseColor),
			golog.WithLevelTag(true),
			golog.WithTimePrecision(3)))
		handlers = append(handlers, consoleHandler)
	}
	if cfg.Logger.Path != "" {
		writer, err := os.OpenFile(cfg.Logger.Path, os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			fileHandler := golog.NewHandler(writer, level, golog.NewTextFormatter(
				golog.WithLevelTag(true),
				golog.WithTimePrecision(3),
			))
			handlers = append(handlers, fileHandler)

		}
		defer writer.Close()
	}
	for _, handler := range handlers {
		logger.AddHandler(handler)
	}
	return logger
}
