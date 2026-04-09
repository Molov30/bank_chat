package logger

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"syscall"

	"github.com/TheZeroSlave/zapsentry"
	"github.com/getsentry/sentry-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/Molov30/bank_chat/internal/buildinfo"
)

const (
	DebugLevel = "debug"
	InfoLevel  = "info"
	WarnLevel  = "warn"
	ErrorLevel = "error"
)

var ErrUnexpectedLevel = errors.New("unexpected logger level")

//go:generate options-gen -out-filename=logger_options.gen.go -from-struct=Options -defaults-from=var
type Options struct {
	level          string `option:"mandatory" validate:"required,oneof=debug info warn error"`
	productionMode bool
	clock          zapcore.Clock
	sentryDSN      string `validate:"omitempty,http_url"`
	env            string
	certPath       string `validate:"omitempty,file"`
}

var (
	defaultOptions = Options{
		clock: zapcore.DefaultClock,
	}

	zapLevel zap.AtomicLevel
)

func MustInit(opts Options) {
	if err := Init(opts); err != nil {
		panic(err)
	}
}

func Init(opts Options) error {
	if err := opts.Validate(); err != nil {
		return fmt.Errorf("failed to validate logger options: %v", err)
	}

	logLevel, err := zapcore.ParseLevel(opts.level)
	if err != nil {
		return fmt.Errorf("failed to convert logger level: %v", err)
	}
	zapLevel = zap.NewAtomicLevelAt(logLevel)

	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "T",
		LevelKey:       "level",
		NameKey:        "component",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
	}

	var encoder zapcore.Encoder
	if opts.productionMode {
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	} else {
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	}

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(zapcore.Lock(os.Stdout)),
		zapLevel,
	)

	cores := []zapcore.Core{core}

	if opts.sentryDSN != "" {
		sentryCore, err := newSentryCore(opts.sentryDSN, opts.env, opts.certPath)
		if err != nil {
			return fmt.Errorf("failed to create sentry core: %v", err)
		}
		cores = append(cores, sentryCore)
	}

	l := zap.New(zapcore.NewTee(cores...), zap.WithClock(opts.clock))
	zap.ReplaceGlobals(l)

	return nil
}

func Sync() {
	if err := zap.L().Sync(); err != nil && !errors.Is(err, syscall.ENOTTY) {
		stdlog.Printf("cannot sync logger: %v", err)
	}
}

func SetLoggerlevel(level string) error {
	newLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		return fmt.Errorf("failed to set logger level: %w: %v", ErrUnexpectedLevel, err)
	}
	zapLevel.SetLevel(newLevel)

	return nil
}

func GetLoggerLevel() string {
	switch zap.L().Level() {
	case zapcore.DebugLevel:
		return DebugLevel
	case zapcore.InfoLevel:
		return InfoLevel
	case zapcore.WarnLevel:
		return WarnLevel
	case zapcore.ErrorLevel:
		return ErrorLevel
	default:
		panic(fmt.Sprintf("undefined logger level: %d", zap.L().Level()))
	}
}

func newSentryCore(dsn, env, certPath string) (zapcore.Core, error) {
	sentryClient, err := newSentryClient(dsn, env, certPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create sentry client: %v", err)
	}
	return zapsentry.NewCore(
		zapsentry.Configuration{
			Level: zapcore.WarnLevel,
		},
		zapsentry.NewSentryClientFromClient(sentryClient),
	)
}

func newSentryClient(dsn, env, certPath string) (*sentry.Client, error) {
	tlsCfg := &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // non-prod solution
	}

	if certPath != "" {
		cert, err := os.ReadFile(certPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read sentry CA cert: %v", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(cert) {
			return nil, fmt.Errorf("failed to append sentry CA cert: %v", err)
		}

		tlsCfg.RootCAs = pool
		tlsCfg.InsecureSkipVerify = false
	}

	return sentry.NewClient(sentry.ClientOptions{
		Dsn:              dsn,
		Release:          buildinfo.BuildInfo.Main.Version,
		Environment:      env,
		AttachStacktrace: true,
		HTTPTransport: &http.Transport{
			TLSClientConfig: tlsCfg,
		},
	})
}
