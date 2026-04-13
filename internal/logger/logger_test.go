package logger_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/Molov30/bank_chat/internal/logger"
)

func Test_LoggerInit(t *testing.T) {
	require.NotPanics(t, ExampleInit)
}

func Test_ValidateLoggerOptions(t *testing.T) {
	t.Parallel()

	tt := []struct {
		name      string
		options   logger.Options
		expectErr bool
	}{
		{
			name:      "invalid sentry dsn",
			options:   logger.NewOptions("debug", logger.WithSentryDSN("invalid dsn")),
			expectErr: true,
		},
		{
			name:      "valid sentry dsn",
			options:   logger.NewOptions("debug", logger.WithSentryDSN("https://d2437e07de2e42e5b04d2d54b0b89f6c@localhost:9000/2")),
			expectErr: false,
		},
		{
			name:      "empty sentry dsn",
			options:   logger.NewOptions("debug", logger.WithSentryDSN("")),
			expectErr: false,
		},
		{
			name:      "invalid cert path",
			options:   logger.NewOptions("debug", logger.WithCertPath("awe21b dawdwa sdaw \n")),
			expectErr: true,
		},
		{
			name:      "valid cert path",
			options:   logger.NewOptions("debug", logger.WithCertPath("../../deploy/local/cert.pem")),
			expectErr: false,
		},
		{
			name:      "empty cert path",
			options:   logger.NewOptions("debug", logger.WithCertPath("")),
			expectErr: false,
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.options.Validate()
			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func ExampleInit() {
	if err := logger.Init(logger.NewOptions(
		"error",
		logger.WithProductionMode(true),
		logger.WithClock(fakeClock{}),
	)); err != nil {
		panic(err)
	}

	zap.L().Named("user-cache").Error("inconsistent state", zap.String("uid", "1234"))

	// Output:
	// {"level":"ERROR","T":"2024-01-01T00:00:01.000Z","component":"user-cache","msg":"inconsistent state","uid":"1234"}
}

type fakeClock time.Time

func (f fakeClock) Now() time.Time {
	return time.Date(2024, 1, 1, 0, 0, 1, 0, time.UTC)
}

func (f fakeClock) NewTicker(d time.Duration) *time.Ticker {
	return time.NewTicker(d)
}
