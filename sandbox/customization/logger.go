package customization

import (
	"fmt"
	"log/slog"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

// Examples for v1/docs/other/logger.md. Replacing the logger is global, so
// these are compiled only.

func loggerConfig() {
	// #region config
	cfg := config.New()
	cfg.EnableInternalLogging = true           // false silences Iridium entirely
	cfg.InternalLogLevel = config.LogLevelInfo // debug, info, warn or error
	// #endregion config
}

// #region adapter
// SlogLogger sends Iridium's logs to log/slog.
type SlogLogger struct {
	Logger *slog.Logger
}

// Iridium hands over a printf format and its arguments: format them,
// don't pass the arguments on as slog attributes.
func (l SlogLogger) Debug(msg string, args ...any) { l.Logger.Debug(fmt.Sprintf(msg, args...)) }
func (l SlogLogger) Info(msg string, args ...any)  { l.Logger.Info(fmt.Sprintf(msg, args...)) }
func (l SlogLogger) Warn(msg string, args ...any)  { l.Logger.Warn(fmt.Sprintf(msg, args...)) }
func (l SlogLogger) Error(msg string, args ...any) { l.Logger.Error(fmt.Sprintf(msg, args...)) }

// #endregion adapter

func setLogger() {
	// #region set
	logger.SetLogger(SlogLogger{Logger: slog.Default()})
	// #endregion set
}

func useLogger() {
	// #region use
	logger.Info("imported %d books", 12)
	logger.Assert("books: no driver configured") // panics in development
	// #endregion use
}

var (
	_ logger.ILogger = SlogLogger{}
	_                = loggerConfig
	_                = setLogger
	_                = useLogger
)
