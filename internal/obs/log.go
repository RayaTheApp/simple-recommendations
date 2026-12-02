package obs

import "log/slog"

// Info writes a structured log line at info level.
func Info(msg string, args ...any) {
	slog.Info(msg, args...)
}
