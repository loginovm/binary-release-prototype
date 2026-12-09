package logging

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Verbose            bool
	Silent             bool
	NoColor            bool
	SyncOnWrite        bool
	LogFile            string
	LogMemory          bool
	LogMemoryPeriodSec int
}

func GetLogger(config *Config, opts ...Option) *zap.Logger {
	if config.Silent {
		return zap.NewNop()
	}

	logOpts := applyOptions(opts...)

	level := zap.NewAtomicLevelAt(zap.DebugLevel)
	development := true
	stackLevel := zap.ErrorLevel
	encoderConfig := getEncoderConfig(config)

	if !config.Verbose {
		development = false
		level.SetLevel(zap.InfoLevel)
	}

	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig),
		logOpts.outputWriteSyncer,
		level,
	)

	if config.SyncOnWrite {
		core = CoreWithSync{core}
	}

	logger := zap.New(
		core,
		zap.ErrorOutput(logOpts.errorWriteSyncer),
	)

	if logOpts.clock != nil {
		logger = logger.WithOptions(zap.WithClock(logOpts.clock))
	}

	if development {
		stackLevel = zap.WarnLevel
		logger = logger.WithOptions(zap.Development())
	}

	return logger.WithOptions(zap.AddStacktrace(stackLevel))
}

func getEncoderConfig(config *Config) zapcore.EncoderConfig {
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("15:04:05.000")
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	if !config.Verbose {
		encoderConfig.TimeKey = zapcore.OmitKey
		encoderConfig.CallerKey = zapcore.OmitKey
	}

	if config.NoColor {
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	}

	return encoderConfig
}
