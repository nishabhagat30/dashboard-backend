package logger

import (
	"fmt"

	"github.com/youorg/event-backend/constants"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger
var SLogger *zap.SugaredLogger

func CreateLogger() *zap.Logger {
	encoderCfg := zap.NewDevelopmentEncoderConfig()
	encoderCfg.EncodeTime = constants.TIME_ENCODING_FORMAT
	encoderCfg.TimeKey = constants.TIMESTAMP_KEY
	encoderCfg.LevelKey = constants.LOGGING_LEVEL_KEY
	encoderCfg.MessageKey = constants.MESSAGE_KEY
	encoderCfg.StacktraceKey = constants.TRACE_KEY

	if constants.LOG_FORMAT == "json" {
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	} else {
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	Logger = configureLogger(encoderCfg)
	SLogger = Logger.Sugar()
	return Logger
}

func configureLogger(encoderCfg zapcore.EncoderConfig) *zap.Logger {
	additionalFields := map[string]interface{}{
		"deployment_env": constants.DEPLOYMENT_ENV,
		"version":        constants.VERSION,
	}

	config := zap.NewDevelopmentConfig()
	config.Encoding = constants.LOG_FORMAT
	config.EncoderConfig = encoderCfg
	config.InitialFields = additionalFields
	config.OutputPaths = []string{"stdout"}

	if constants.DEPLOYMENT_ENV == constants.PRODUCTION_ENV {
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		fmt.Printf("Production environment: %v\n", constants.DEPLOYMENT_ENV)
	} else {
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		fmt.Printf("Development environment: %v\n", constants.DEPLOYMENT_ENV)
	}

	return zap.Must(config.Build())
}

func FetchLogger() *zap.Logger {
	return Logger
}

func FetchSugaredLogger() *zap.SugaredLogger {
	return Logger.Sugar()
}
