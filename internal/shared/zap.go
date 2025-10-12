package shared

import "go.uber.org/zap"

func ZapLogger(cfg *Config) *zap.Logger {
	logger := zap.Must(zap.NewProduction())
	if cfg.LoggerMode == "debug" {
		logger = zap.Must(zap.NewDevelopment())
	}
	return logger
}
