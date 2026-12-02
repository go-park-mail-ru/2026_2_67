package common

import (
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestNewLoggerSelectsEnvironment(t *testing.T) {
	for _, tt := range []struct {
		env       string
		wantDebug bool
	}{
		{env: "PrOdUcTiOn", wantDebug: false},
		{env: "development", wantDebug: true},
		{env: "", wantDebug: true},
	} {
		t.Run(tt.env, func(t *testing.T) {
			t.Setenv("LOGGER", tt.env)
			logger, err := NewLogger()
			if err != nil {
				t.Fatal(err)
			}
			defer logger.Sync()
			if got := logger.Core().Enabled(zapcore.DebugLevel); got != tt.wantDebug {
				t.Fatalf("debug enabled = %v, want %v", got, tt.wantDebug)
			}
		})
	}
}
