package logger

import "go.uber.org/zap"

// Log is the package-level zap logger used across the application.
var Log *zap.Logger

// Init initializes the global zap logger. It uses a production
// configuration (JSON output, info level) suitable for containerized
// deployments.
func Init() error {
	l, err := zap.NewProduction()
	if err != nil {
		return err
	}
	Log = l
	return nil
}

// Sync flushes any buffered log entries. It should be called before the
// application exits.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
