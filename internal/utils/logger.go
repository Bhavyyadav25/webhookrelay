package utils

import (
	"time"

	"github.com/Bhavyyadav25/loghq"
)

var Logger *loghq.Logger

func InitLogger() {
	// Optional: file writer (you can enable later)
	fw, err := loghq.NewFileWriter(loghq.FileConfig{
		Path:       "logs/app.log",
		MaxSize:    50 * 1024 * 1024, // 50MB
		MaxAge:     7 * 24 * time.Hour,
		MaxBackups: 3,
		Compress:   true,
	})
	if err != nil {
		// fallback to console only
		Logger = loghq.New(
			loghq.WithHandler(loghq.NewConsoleHandler()),
			loghq.WithCaller(true),
		)
		return
	}

	// Multi handler: console + JSON file
	Logger = loghq.New(
		loghq.WithLevel(loghq.DebugLevel),
		loghq.WithCaller(true),
		loghq.WithStackLevel(loghq.ErrorLevel),
		loghq.WithHandler(
			loghq.NewMultiHandler(
				loghq.NewConsoleHandler(),           // pretty logs
				loghq.NewJSONHandler(fw),            // structured logs
			),
		),
	)
}

// Convenience wrappers (optional but clean)
func Info(msg string, args ...any) {
	Logger.Info(msg, args...)
}

func Error(msg string, args ...any) {
	Logger.Error(msg, args...)
}

func Fatal(msg string, args ...any) {
	Logger.Fatal(msg, args...)
}