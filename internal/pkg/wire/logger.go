package wire

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hubeadmin/slops/pkg/constants"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

/*
ProvideLogger initializes and configures a new *zap.SugaredLogger.

This function sets up a logger with a "tee" core, directing log output
to two destinations simultaneously: a rolling log file and the console (stdout).
The configuration of the logger is primarily controlled through environment
variables. If an environment variable is not set or contains an invalid value,
the logger will fall back to a predefined default, and a warning will be
printed to stdout.

Configuration via Environment Variables:

The logger reads the following environment variables, prefixed with the value of
constants.AEnvPrefix:

  - ${SLOPS_ENV_PREFIX}LOG_FILE: The path to the log file.
    Default: constants.DefaultLogFilePath

  - ${SLOPS_ENV_PREFIX}LOG_LEVEL: The logging level for the console output.
    Valid values: "debug", "info", "warn", "error".
    Default: "info"

  - ${SLOPS_ENV_PREFIX}LOG_RETENTION_DAYS: The maximum number of days to retain old log files.
    Must be an integer.
    Default: constants.DefaultLogRetentionDays

  - ${SLOPS_ENV_PREFIX}LOG_MAX_SIZE: The maximum size in megabytes a log file can reach
    before it is rotated. Must be an integer.
    Default: constants.DefaultMaxLogSize

  - ${SLOPS_ENV_PREFIX}LOG_COMPRESS: Determines whether rotated log files should be compressed.
    Must be a boolean ("true" or "false").
    Default: constants.DefaultLogCompress
*/
func ProvideLogger() *zap.SugaredLogger {
	logFileWriter := &lumberjack.Logger{
		Filename:   constants.DefaultLogFilePath,
		MaxSize:    constants.DefaultMaxLogSize,
		MaxBackups: 1,
		MaxAge:     constants.DefaultLogRetentionDays,
		Compress:   constants.DefaultLogCompress,
	}

	var defferedLog []string

	if logFile := os.Getenv(fmt.Sprintf("%sLOG_FILE", constants.ProjectEnvPrefix)); logFile == "" {
		logFileWriter.Filename = logFile
	}

	logLevel := os.Getenv(fmt.Sprintf("%sLOG_LEVEL", constants.ProjectEnvPrefix))

	logRetentionDaysEnv := fmt.Sprintf("%sLOG_RETENTION_DAYS", constants.ProjectEnvPrefix)

	if logRetentionDays := os.Getenv(logRetentionDaysEnv); logRetentionDays != "" {
		if logRetentionDaysInt, convError := strconv.Atoi(logRetentionDays); convError == nil {
			logFileWriter.MaxAge = logRetentionDaysInt
		} else {
			defferedLog = append(defferedLog, fmt.Sprintf(
				"%s: Failed to parse log retention days, must be an int", logRetentionDaysEnv),
			)
		}
	}

	logMaxSizeEnv := fmt.Sprintf("%sLOG_MAX_SIZE", constants.ProjectEnvPrefix)

	if logMaxSize := os.Getenv(logMaxSizeEnv); logMaxSize != "" {
		if logMaxSizeInt, convError := strconv.Atoi(logMaxSize); convError == nil {
			logFileWriter.MaxSize = logMaxSizeInt
		} else {
			defferedLog = append(defferedLog,
				fmt.Sprintf("%s: Failed to parse log max size bytes, must be an int", logMaxSizeEnv),
			)
		}
	}

	logCompressEnv := fmt.Sprintf("%sLOG_COMPRESS", constants.ProjectEnvPrefix)

	if logCompress := os.Getenv(logCompressEnv); logCompress != "" {
		if logCompressBool, convErr := strconv.ParseBool(logCompress); convErr == nil {
			logFileWriter.Compress = logCompressBool
		} else {
			defferedLog = append(defferedLog,
				fmt.Sprintf("%s: Failed to parse log compression, must be a boolean", logCompressEnv),
			)
		}
	}

	zapLevel := zapcore.InfoLevel

	switch logLevel {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	}

	productionEncoderConfig := zap.NewProductionEncoderConfig()
	productionEncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	productionEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	productionEncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	productionEncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.DateTime)

	core := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewJSONEncoder(productionEncoderConfig), zapcore.AddSync(logFileWriter), zapcore.DebugLevel,
		),
		zapcore.NewCore(zapcore.NewConsoleEncoder(productionEncoderConfig), zapcore.AddSync(os.Stdout), zapLevel),
	)

	logger := zap.New(core).Sugar()
	for _, dLog := range defferedLog {
		logger.Info(dLog)
	}

	return logger
}
