package common

import (
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestNewLoggerModes(t *testing.T) {
	for _, tt := range []struct {
		env   string
		debug bool
	}{{"PrOdUcTiOn", false}, {"development", true}, {"", true}} {
		t.Run(tt.env, func(t *testing.T) {
			t.Setenv("LOGGER", tt.env)
			logger, err := NewLogger()
			if err != nil {
				t.Fatal(err)
			}
			defer logger.Sync()
			if got := logger.Core().Enabled(zapcore.DebugLevel); got != tt.debug {
				t.Fatalf("debug enabled = %v, want %v", got, tt.debug)
			}
		})
	}
}
