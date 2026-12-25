package logger

import (
	"context"
	"fmt"

	"github.com/databricks/databricks-sdk-go/logger"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type TfLogger struct {
	ctx context.Context
}

// This function expects the context to have the logger key configured to hold the logger.
// Please see: GetProviderRootLogger defined in terraform-plugin-log here: https://github.com/hashicorp/terraform-plugin-log/blob/main/internal/logging/provider.go#L14 for reference.
func NewTfLogger(ctx context.Context) *TfLogger {
	return &TfLogger{ctx: ctx}
}

func SetTfLogger(tfLogger *TfLogger) {
	logger.DefaultLogger = tfLogger
}

// This function is always enabled because TfLogger implements the Logger interface from Go SDK and there we check
// if the logging is enabled based on level (which default to Info).
// This however isn't possible here since tflog isn't enabled / disabled based on log level.
// Omitting is done internally through the `ShouldOmit` method that filters based on logger configurations.
func (l *TfLogger) Enabled(_ context.Context, _ logger.Level) bool {
	return true
}

func (l *TfLogger) Tracef(_ context.Context, format string, v ...any) {
	tflog.Trace(l.ctx, fmt.Sprintf(format, v...), nil)
}

func (l *TfLogger) Debugf(_ context.Context, format string, v ...any) {
	tflog.Debug(l.ctx, fmt.Sprintf(format, v...), nil)
}

func (l *TfLogger) Infof(_ context.Context, format string, v ...any) {
	tflog.Info(l.ctx, fmt.Sprintf(format, v...), nil)
}

func (l *TfLogger) Warnf(_ context.Context, format string, v ...any) {
	tflog.Warn(l.ctx, fmt.Sprintf(format, v...), nil)
}

func (l *TfLogger) Errorf(_ context.Context, format string, v ...any) {
	tflog.Error(l.ctx, fmt.Sprintf(format, v...), nil)
}
