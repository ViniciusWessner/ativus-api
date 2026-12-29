package logging

import "go.uber.org/zap"

func New() *zap.Logger {
    cfg := zap.NewDevelopmentConfig()
    cfg.EncoderConfig.TimeKey = ""
    cfg.DisableCaller = true

    logger, err := cfg.Build()
    if err != nil {
        panic(err)
    }
    return logger
}